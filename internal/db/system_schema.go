package db

import (
	"database/sql"
	"fmt"
	"time"
)

const (
	MetaKeySchemaMode = "schema_mode"
	MetaKeyVersion    = "version"
	MetaKeyCreatedAt  = "created_at"
	CurrentVersion    = "0.3.0"
)

const systemSchemaDDL = `
CREATE TABLE IF NOT EXISTS _lsql_meta (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS _lsql_commands (
    name        TEXT PRIMARY KEY,
    query       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`

// InitSystemSchema garante que as tabelas internas (_lsql_meta e _lsql_commands) existam
// e grava os metadados iniciais caso ainda não estejam definidos.
func (d *Database) InitSystemSchema(mode string) error {
	if mode == "" {
		mode = "default"
	}

	if _, err := d.conn.Exec(systemSchemaDDL); err != nil {
		return fmt.Errorf("failed to create system tables: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339)

	// INSERT OR IGNORE preserva o schema_mode original caso o banco já existisse
	metaEntries := []struct {
		key string
		val string
	}{
		{MetaKeySchemaMode, mode},
		{MetaKeyVersion, CurrentVersion},
		{MetaKeyCreatedAt, now},
	}

	for _, entry := range metaEntries {
		_, err := d.conn.Exec(
			`INSERT OR IGNORE INTO _lsql_meta (key, value) VALUES (?, ?);`,
			entry.key, entry.val,
		)
		if err != nil {
			return fmt.Errorf("failed to seed _lsql_meta (%s): %w", entry.key, err)
		}
	}

	return nil
}

// GetMeta busca o valor de uma chave na tabela interna _lsql_meta.
func (d *Database) GetMeta(key string) (string, error) {
	var val string
	err := d.conn.QueryRow(`SELECT value FROM _lsql_meta WHERE key = ?;`, key).Scan(&val)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", err
	}
	return val, nil
}

// GetSchemaMode retorna o modo do banco ('default' ou 'blank') registrado em _lsql_meta.
func (d *Database) GetSchemaMode() (string, error) {
	return d.GetMeta(MetaKeySchemaMode)
}
