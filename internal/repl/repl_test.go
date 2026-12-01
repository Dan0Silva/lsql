package repl

import (
	"bytes"
	"strings"
	"testing"

	"github.com/v0rtx/lsql/internal/config"
	"github.com/v0rtx/lsql/internal/db"
)

func TestREPLMultiLineAndBuiltins(t *testing.T) {
	database, err := db.OpenAndInit(":memory:", "blank")
	if err != nil {
		t.Fatalf("failed to open in-memory db: %v", err)
	}
	defer database.Close()

	cfg := &config.Config{
		DBPath: ":memory:",
		Theme:  "amber",
	}

	var out bytes.Buffer
	r := New(database, cfg, "", &out)

	sessionInput := strings.Join([]string{
		"CREATE TABLE ledger (",
		"    id INTEGER PRIMARY KEY,",
		"    description TEXT,",
		"    amount REAL",
		");",
		"INSERT INTO ledger (description, amount) VALUES ('Salario', 4500.00), ('Internet', -120.50);",
		"SELECT description, amount FROM ledger ORDER BY id;",
		"tables",
		"status",
		"theme green",
		"exit",
	}, "\n")

	if err := r.RunWithReader(strings.NewReader(sessionInput)); err != nil {
		t.Fatalf("REPL session failed: %v", err)
	}

	output := out.String()
	expectedChecks := []string{
		"LSQL — LEDGER STRUCTURED QUERY LANGUAGE",
		"2 rows affected",
		"Salario",
		"4500",
		"-120.5",
		"2 rows returned",
		"ledger",
		"Tema alterado para 'green'",
	}

	for _, exp := range expectedChecks {
		if !strings.Contains(output, exp) {
			t.Errorf("expected REPL output to contain %q, got:\n%s", exp, output)
		}
	}
}

func TestStatementComplete(t *testing.T) {
	if statementComplete("SELECT * FROM ledger") {
		t.Errorf("expected incomplete statement without semicolon")
	}
	if !statementComplete("SELECT * FROM ledger;") {
		t.Errorf("expected complete statement with semicolon")
	}
	if statementComplete("INSERT INTO ledger VALUES ('texto com ; dentro'") {
		t.Errorf("expected incomplete statement when semicolon is inside quotes")
	}
	if !statementComplete("INSERT INTO ledger VALUES ('texto com ; dentro');") {
		t.Errorf("expected complete statement when closing semicolon is outside quotes")
	}
}

func TestREPLCustomCommandsLifecycle(t *testing.T) {
	database, err := db.OpenAndInit(":memory:", "blank")
	if err != nil {
		t.Fatalf("failed to open in-memory db: %v", err)
	}
	defer database.Close()

	cfg := &config.Config{
		DBPath: ":memory:",
		Theme:  "amber",
	}

	var out bytes.Buffer
	r := New(database, cfg, "", &out)

	sessionInput := strings.Join([]string{
		"CREATE TABLE movimentacoes (id INTEGER PRIMARY KEY, data TEXT, descricao TEXT, valor REAL);",
		"INSERT INTO movimentacoes (data, descricao, valor) VALUES ('05/11/2026', 'Salario', 6000.00), ('10/11/2026', 'Aluguel', -1800.00), ('20/11/2026', 'Mercado', -700.00), ('15/12/2026', 'Bonus Dezembro', 2000.00);",
		"add-command get-balance",
		"Resumo de entradas e saidas no periodo",
		"SELECT",
		"  printf('%.2f', COALESCE(SUM(CASE WHEN valor > 0 THEN valor ELSE 0 END), 0)) AS Entradas,",
		"  printf('%.2f', COALESCE(SUM(CASE WHEN valor < 0 THEN ABS(valor) ELSE 0 END), 0)) AS Saidas,",
		"  printf('%.2f', COALESCE(SUM(valor), 0)) AS Liquido",
		"FROM movimentacoes",
		"WHERE iso_date(data) >= ?",
		"  AND iso_date(data) <= ?;",
		"list-commands",
		"get-balance 01/11/2026 01/12/2026",
		"edit-command get-balance",
		"Resumo atualizado com contagem",
		"SELECT COUNT(*) AS TotalLancamentos, printf('%.2f', SUM(valor)) AS Liquido",
		"FROM movimentacoes",
		"WHERE iso_date(data) >= $1 AND iso_date(data) <= $2;",
		"get-balance 01/11/2026 01/12/2026",
		"rm-command get-balance",
		"y",
		"list-commands",
		"exit",
	}, "\n")

	if err := r.RunWithReader(strings.NewReader(sessionInput)); err != nil {
		t.Fatalf("REPL custom command session failed: %v", err)
	}

	output := out.String()
	expectedChecks := []string{
		"Comando 'get-balance' salvo com sucesso (2 parâmetro(s) detectado(s))",
		"6000.00",
		"2500.00",
		"3500.00",
		"Comando 'get-balance' atualizado com sucesso (2 parâmetro(s))",
		"TotalLancamentos",
		"Comando 'get-balance' removido",
		"Nenhum comando customizado cadastrado",
	}

	for _, exp := range expectedChecks {
		if !strings.Contains(output, exp) {
			t.Errorf("expected REPL output to contain %q, got:\n%s", exp, output)
		}
	}
}
