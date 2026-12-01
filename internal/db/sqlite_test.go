package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenAndInit(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "nested", "folder", "test_lsql.db")

	database, err := OpenAndInit(dbPath, "blank")
	if err != nil {
		t.Fatalf("OpenAndInit failed: %v", err)
	}
	defer database.Close()

	// Verifica se o arquivo físico foi criado no disco
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("expected database file to exist at %q: %v", dbPath, err)
	}

	// Verifica o schema_mode gravado em _lsql_meta
	mode, err := database.GetSchemaMode()
	if err != nil {
		t.Fatalf("GetSchemaMode failed: %v", err)
	}
	if mode != "blank" {
		t.Errorf("expected schema_mode 'blank', got %q", mode)
	}

	version, err := database.GetMeta(MetaKeyVersion)
	if err != nil {
		t.Fatalf("GetMeta(version) failed: %v", err)
	}
	if version != CurrentVersion {
		t.Errorf("expected version %q, got %q", CurrentVersion, version)
	}

	// Verifica se a tabela _lsql_commands existe e aceita inserções
	_, err = database.Conn().Exec(
		`INSERT INTO _lsql_commands (name, query, description) VALUES (?, ?, ?);`,
		"get-balance",
		"SELECT 1;",
		"Teste de comando customizado",
	)
	if err != nil {
		t.Fatalf("failed to insert into _lsql_commands: %v", err)
	}

	// Reabrir com outro modo não deve sobrescrever o schema_mode existente
	if err := database.InitSystemSchema("default"); err != nil {
		t.Fatalf("second InitSystemSchema failed: %v", err)
	}
	modeAfter, err := database.GetSchemaMode()
	if err != nil {
		t.Fatalf("GetSchemaMode after re-init failed: %v", err)
	}
	if modeAfter != "blank" {
		t.Errorf("expected schema_mode to remain 'blank', got %q", modeAfter)
	}
}

func TestExecuteAndListUserTables(t *testing.T) {
	database, err := OpenAndInit(":memory:", "blank")
	if err != nil {
		t.Fatalf("OpenAndInit(:memory:) failed: %v", err)
	}
	defer database.Close()

	// 1. DDL: CREATE TABLE
	res, err := database.Execute(`CREATE TABLE accounts (id INTEGER PRIMARY KEY, name TEXT, balance REAL);`)
	if err != nil {
		t.Fatalf("CREATE TABLE failed: %v", err)
	}
	if res.IsQuery {
		t.Errorf("expected CREATE TABLE IsQuery=false")
	}

	// 2. DML: INSERT
	res, err = database.Execute(`INSERT INTO accounts (name, balance) VALUES ('Conta Corrente', 1250.50), ('Reserva', 5000);`)
	if err != nil {
		t.Fatalf("INSERT failed: %v", err)
	}
	if res.RowsAffected != 2 {
		t.Errorf("expected 2 rows affected, got %d", res.RowsAffected)
	}

	// 3. DQL: SELECT
	res, err = database.Execute(`SELECT id, name, balance FROM accounts ORDER BY id;`)
	if err != nil {
		t.Fatalf("SELECT failed: %v", err)
	}
	if !res.IsQuery {
		t.Errorf("expected SELECT IsQuery=true")
	}
	if len(res.Columns) != 3 || len(res.Rows) != 2 {
		t.Fatalf("unexpected columns (%d) or rows (%d)", len(res.Columns), len(res.Rows))
	}
	if res.Rows[0][1] != "Conta Corrente" {
		t.Errorf("expected first account name 'Conta Corrente', got %q", res.Rows[0][1])
	}

	// 4. ListUserTables deve retornar 'accounts', mas ocultar '_lsql_meta' e '_lsql_commands'
	tablesRes, err := database.ListUserTables()
	if err != nil {
		t.Fatalf("ListUserTables failed: %v", err)
	}
	if len(tablesRes.Rows) != 1 || tablesRes.Rows[0][0] != "accounts" {
		t.Errorf("expected ListUserTables to return only 'accounts', got %+v", tablesRes.Rows)
	}
}
