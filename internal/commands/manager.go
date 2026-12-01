package commands

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/v0rtx/lsql/internal/db"
)

var validCommandNameRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,63}$`)

// ReservedWords lista nomes de comandos internos e palavras-chave SQL que não podem ser sobrescritos.
var ReservedWords = map[string]bool{
	"help":         true,
	"exit":         true,
	"quit":         true,
	"clear":        true,
	"cls":          true,
	"tables":       true,
	"schema":       true,
	"status":       true,
	"theme":        true,
	"report":       true,
	"add-command":  true,
	"edit-command": true,
	"rm-command":   true,
	"list-commands": true,
	"commands":     true,
	"select":       true,
	"insert":       true,
	"update":       true,
	"delete":       true,
	"create":       true,
	"drop":         true,
	"alter":        true,
	"pragma":       true,
	"begin":        true,
	"commit":       true,
	"rollback":     true,
	"with":         true,
	"explain":      true,
}

// CustomCommand representa um comando customizado salvo na tabela interna `_lsql_commands`.
type CustomCommand struct {
	Name        string
	Query       string
	Description string
	ParamCount  int
	CreatedAt   string
	UpdatedAt   string
}

// Manager gerencia o CRUD e a execução de comandos customizados no banco SQLite.
type Manager struct {
	database *db.Database
}

// NewManager cria um gerenciador de comandos customizados associado ao banco ativo.
func NewManager(database *db.Database) *Manager {
	return &Manager{database: database}
}

// ValidateName verifica se o nome do comando é válido e não colide com palavras reservadas do SQL/LSQL.
func ValidateName(name string) error {
	clean := strings.TrimSpace(name)
	if clean == "" {
		return errors.New("o nome do comando não pode ser vazio")
	}
	if !validCommandNameRe.MatchString(clean) {
		return fmt.Errorf("nome de comando %q inválido (use letras, números, '-' ou '_', iniciando com letra)", clean)
	}
	if ReservedWords[strings.ToLower(clean)] {
		return fmt.Errorf("o nome %q é reservado pelo sistema ou pelo SQLite", clean)
	}
	return nil
}

// Add cadastra um novo comando customizado em `_lsql_commands`.
func (m *Manager) Add(name, query, description string) error {
	cleanName := strings.ToLower(strings.TrimSpace(name))
	if err := ValidateName(cleanName); err != nil {
		return err
	}

	cleanQuery := strings.TrimSpace(query)
	if cleanQuery == "" {
		return errors.New("a query SQL do comando não pode ser vazia")
	}

	existing, err := m.Get(cleanName)
	if err != nil {
		return err
	}
	if existing != nil {
		return fmt.Errorf("o comando %q já existe (use 'edit-command %s' para alterá-lo)", cleanName, cleanName)
	}

	_, err = m.database.Conn().Exec(
		`INSERT INTO _lsql_commands (name, query, description, created_at, updated_at)
		 VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);`,
		cleanName, cleanQuery, strings.TrimSpace(description),
	)
	if err != nil {
		return fmt.Errorf("erro ao salvar comando %q: %w", cleanName, err)
	}
	return nil
}

// Update atualiza a query e a descrição de um comando customizado existente.
func (m *Manager) Update(name, query, description string) error {
	cleanName := strings.ToLower(strings.TrimSpace(name))
	cleanQuery := strings.TrimSpace(query)
	if cleanQuery == "" {
		return errors.New("a query SQL do comando não pode ser vazia")
	}

	res, err := m.database.Conn().Exec(
		`UPDATE _lsql_commands
		 SET query = ?, description = ?, updated_at = CURRENT_TIMESTAMP
		 WHERE name = ?;`,
		cleanQuery, strings.TrimSpace(description), cleanName,
	)
	if err != nil {
		return fmt.Errorf("erro ao atualizar comando %q: %w", cleanName, err)
	}

	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("comando %q não encontrado", cleanName)
	}
	return nil
}

// Remove exclui um comando customizado de `_lsql_commands`.
func (m *Manager) Remove(name string) error {
	cleanName := strings.ToLower(strings.TrimSpace(name))
	res, err := m.database.Conn().Exec(`DELETE FROM _lsql_commands WHERE name = ?;`, cleanName)
	if err != nil {
		return fmt.Errorf("erro ao remover comando %q: %w", cleanName, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("comando %q não encontrado", cleanName)
	}
	return nil
}

// Get busca um comando customizado pelo nome (retorna nil, nil caso não exista).
func (m *Manager) Get(name string) (*CustomCommand, error) {
	cleanName := strings.ToLower(strings.TrimSpace(name))
	var cmd CustomCommand
	err := m.database.Conn().QueryRow(
		`SELECT name, query, description, created_at, updated_at
		 FROM _lsql_commands
		 WHERE name = ?;`,
		cleanName,
	).Scan(&cmd.Name, &cmd.Query, &cmd.Description, &cmd.CreatedAt, &cmd.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	cmd.ParamCount = AnalyzePlaceholders(cmd.Query)
	return &cmd, nil
}

// List retorna todos os comandos customizados cadastrados ordenados por nome.
func (m *Manager) List() ([]CustomCommand, error) {
	rows, err := m.database.Conn().Query(
		`SELECT name, query, description, created_at, updated_at
		 FROM _lsql_commands
		 ORDER BY name ASC;`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []CustomCommand
	for rows.Next() {
		var cmd CustomCommand
		if err := rows.Scan(&cmd.Name, &cmd.Query, &cmd.Description, &cmd.CreatedAt, &cmd.UpdatedAt); err != nil {
			return nil, err
		}
		cmd.ParamCount = AnalyzePlaceholders(cmd.Query)
		list = append(list, cmd)
	}
	return list, rows.Err()
}

// Execute localiza um comando customizado, faz o bind posicional/numerado dos argumentos
// (com suporte a datas dd/mm/yyyy) e executa a query no SQLite.
func (m *Manager) Execute(name string, rawArgs []string) (*db.QueryResult, error) {
	cmd, err := m.Get(name)
	if err != nil {
		return nil, err
	}
	if cmd == nil {
		return nil, fmt.Errorf("comando customizado %q não encontrado", name)
	}

	sqlQuery, bindArgs, err := PrepareParameterizedQuery(cmd.Query, rawArgs)
	if err != nil {
		return nil, fmt.Errorf("[%s] %w", cmd.Name, err)
	}

	return m.database.Execute(sqlQuery, bindArgs...)
}
