package db

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"modernc.org/sqlite"
)

var registerFuncsOnce sync.Once

func registerCustomSQLiteFunctions() {
	registerFuncsOnce.Do(func() {
		// iso_date('dd/mm/yyyy') -> 'yyyy-mm-dd' (se já estiver em yyyy-mm-dd, retorna como está)
		_ = sqlite.RegisterDeterministicScalarFunction("iso_date", 1, func(ctx *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			if len(args) == 0 || args[0] == nil {
				return nil, nil
			}
			s := strings.TrimSpace(fmt.Sprintf("%v", args[0]))
			if iso, ok := parseBRDateToISO(s); ok {
				return iso, nil
			}
			return s, nil
		})

		// br_date('yyyy-mm-dd') -> 'dd/mm/yyyy' (se já estiver em dd/mm/yyyy, retorna como está)
		_ = sqlite.RegisterDeterministicScalarFunction("br_date", 1, func(ctx *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			if len(args) == 0 || args[0] == nil {
				return nil, nil
			}
			s := strings.TrimSpace(fmt.Sprintf("%v", args[0]))
			if len(s) >= 10 && s[4] == '-' && s[7] == '-' {
				return s[8:10] + "/" + s[5:7] + "/" + s[0:4], nil
			}
			return s, nil
		})
	})
}

func parseBRDateToISO(s string) (string, bool) {
	if len(s) == 10 && s[2] == '/' && s[5] == '/' {
		t, err := time.Parse("02/01/2006", s)
		if err == nil {
			return t.Format("2006-01-02"), true
		}
	}
	return "", false
}

// QueryResult armazena o retorno estruturado de qualquer query SQL executada no motor.
type QueryResult struct {
	Columns      []string
	Rows         [][]string
	RowsAffected int64
	Duration     time.Duration
	IsQuery      bool
}

// Database encapsula a conexão SQLite e o caminho do arquivo ativo.
type Database struct {
	conn *sql.DB
	path string
}

// Open abre (ou cria) um arquivo de banco de dados SQLite no caminho especificado,
// garantindo que o diretório pai exista e ativando chaves estrangeiras.
func Open(dbPath string) (*Database, error) {
	if dbPath == "" {
		return nil, fmt.Errorf("database path cannot be empty")
	}

	registerCustomSQLiteFunctions()

	if dbPath != ":memory:" {
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("failed to create database directory %q: %w", dir, err)
		}
	}

	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database: %w", err)
	}

	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to connect to sqlite database: %w", err)
	}

	// Ativa suporte a foreign keys por padrão
	if _, err := conn.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to enable foreign_keys pragma: %w", err)
	}

	return &Database{
		conn: conn,
		path: dbPath,
	}, nil
}

// OpenAndInit abre (ou cria) o arquivo SQLite e inicializa as tabelas internas do sistema.
func OpenAndInit(dbPath, mode string) (*Database, error) {
	d, err := Open(dbPath)
	if err != nil {
		return nil, err
	}
	if err := d.InitSystemSchema(mode); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

// Conn retorna a instância subjacente *sql.DB para execução de queries.
func (d *Database) Conn() *sql.DB {
	return d.conn
}

// Path retorna o caminho do arquivo SQLite aberto.
func (d *Database) Path() string {
	return d.path
}

// Close encerra a conexão com o banco SQLite.
func (d *Database) Close() error {
	if d == nil || d.conn == nil {
		return nil
	}
	return d.conn.Close()
}

// Execute roda uma instrução SQL arbitrária e retorna colunas/linhas (para queries de leitura
// ou cláusulas RETURNING) ou a contagem de linhas afetadas (para escrita/DDL).
func (d *Database) Execute(query string, args ...any) (*QueryResult, error) {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return &QueryResult{}, nil
	}

	start := time.Now()

	if isRowReturningStatement(trimmed) {
		rows, err := d.conn.Query(trimmed, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		cols, err := rows.Columns()
		if err != nil {
			return nil, err
		}

		var resultRows [][]string
		for rows.Next() {
			rawValues := make([]any, len(cols))
			scanArgs := make([]any, len(cols))
			for i := range rawValues {
				scanArgs[i] = &rawValues[i]
			}

			if err := rows.Scan(scanArgs...); err != nil {
				return nil, err
			}

			rowStr := make([]string, len(cols))
			for i, v := range rawValues {
				rowStr[i] = formatSQLValue(v)
			}
			resultRows = append(resultRows, rowStr)
		}

		if err := rows.Err(); err != nil {
			return nil, err
		}

		return &QueryResult{
			Columns:  cols,
			Rows:     resultRows,
			Duration: time.Since(start),
			IsQuery:  true,
		}, nil
	}

	res, err := d.conn.Exec(trimmed, args...)
	if err != nil {
		return nil, err
	}

	affected, _ := res.RowsAffected()
	return &QueryResult{
		RowsAffected: affected,
		Duration:     time.Since(start),
		IsQuery:      false,
	}, nil
}

// ListUserTables lista as tabelas criadas pelo usuário, ocultando tabelas internas (_lsql_* e sqlite_*).
func (d *Database) ListUserTables() (*QueryResult, error) {
	const q = `
SELECT
    name AS "Tabela",
    type AS "Tipo"
FROM sqlite_master
WHERE type IN ('table', 'view')
  AND name NOT LIKE 'sqlite_%'
  AND name NOT LIKE '_lsql_%'
ORDER BY name;
`
	return d.Execute(q)
}

func isRowReturningStatement(q string) bool {
	cleaned := stripLeadingComments(q)
	upper := strings.ToUpper(cleaned)

	prefixes := []string{"SELECT", "PRAGMA", "EXPLAIN", "VALUES", "WITH"}
	for _, p := range prefixes {
		if strings.HasPrefix(upper, p+" ") ||
			strings.HasPrefix(upper, p+"\t") ||
			strings.HasPrefix(upper, p+"\n") ||
			strings.HasPrefix(upper, p+"(") ||
			strings.TrimSuffix(upper, ";") == p {
			// Para CTEs (WITH ...), verifica se é uma query de leitura ou tem RETURNING
			if p == "WITH" {
				return strings.Contains(upper, "SELECT") || strings.Contains(upper, "RETURNING ")
			}
			return true
		}
	}

	return strings.Contains(upper, " RETURNING ")
}

func stripLeadingComments(q string) string {
	s := strings.TrimSpace(q)
	for {
		if strings.HasPrefix(s, "--") {
			idx := strings.IndexByte(s, '\n')
			if idx == -1 {
				return ""
			}
			s = strings.TrimSpace(s[idx+1:])
			continue
		}
		if strings.HasPrefix(s, "/*") {
			idx := strings.Index(s, "*/")
			if idx == -1 {
				return ""
			}
			s = strings.TrimSpace(s[idx+2:])
			continue
		}
		break
	}
	return s
}

func formatSQLValue(v any) string {
	if v == nil {
		return "NULL"
	}
	switch val := v.(type) {
	case []byte:
		return string(val)
	case float64:
		// Se tiver parte decimal relevante para finanças, mantém formatação limpa
		return fmt.Sprintf("%v", val)
	default:
		return fmt.Sprintf("%v", val)
	}
}
