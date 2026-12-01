package commands

import (
	"testing"

	"github.com/v0rtx/lsql/internal/db"
)

func TestAnalyzeAndPreparePlaceholders(t *testing.T) {
	// 1. Query de 7 linhas estilo get-balance com '?' posicionais
	queryPositional := `
SELECT
    COALESCE(SUM(CASE WHEN valor > 0 THEN valor ELSE 0 END), 0) AS "Entradas",
    COALESCE(SUM(CASE WHEN valor < 0 THEN ABS(valor) ELSE 0 END), 0) AS "Saidas",
    COALESCE(SUM(valor), 0) AS "Saldo"
FROM lancamentos
WHERE data >= ?
  AND data <= ?;
`
	if count := AnalyzePlaceholders(queryPositional); count != 2 {
		t.Fatalf("expected 2 positional placeholders, got %d", count)
	}

	_, args, err := PrepareParameterizedQuery(queryPositional, []string{"01/11/2026", "01/12/2026"})
	if err != nil {
		t.Fatalf("PrepareParameterizedQuery failed: %v", err)
	}
	if len(args) != 2 || args[0] != "2026-11-01" || args[1] != "2026-12-01" {
		t.Errorf("expected dates normalized to [2026-11-01, 2026-12-01], got %+v", args)
	}

	// 2. Query com placeholders numerados ($1, $2) reutilizados e comentários/strings com '?'
	queryNumbered := `
-- Comentário com ? e $99 que deve ser ignorado
SELECT '$1 literal com ?' AS info
FROM lancamentos
WHERE (data >= $1 AND data <= $2)
   OR (data_pagamento >= $1 AND data_pagamento <= $2);
`
	if count := AnalyzePlaceholders(queryNumbered); count != 2 {
		t.Fatalf("expected 2 numbered placeholders, got %d", count)
	}

	_, numArgs, err := PrepareParameterizedQuery(queryNumbered, []string{"05/11/2026", "25/11/2026"})
	if err != nil {
		t.Fatalf("PrepareParameterizedQuery numbered failed: %v", err)
	}
	if len(numArgs) != 4 {
		t.Fatalf("expected 4 bound values for repeated $1/$2, got %d (%+v)", len(numArgs), numArgs)
	}
	if numArgs[0] != "2026-11-05" || numArgs[1] != "2026-11-25" || numArgs[2] != "2026-11-05" || numArgs[3] != "2026-11-25" {
		t.Errorf("unexpected bound order: %+v", numArgs)
	}

	// 3. Erro quando faltam argumentos
	if _, _, err := PrepareParameterizedQuery(queryPositional, []string{"01/11/2026"}); err == nil {
		t.Errorf("expected error when passing 1 argument to 2-param query")
	}
}

func TestParseCLITokens(t *testing.T) {
	tokens, err := ParseCLITokens(`add-expense 15/11/2026 "Almoço Executivo" -45.90`)
	if err != nil {
		t.Fatalf("ParseCLITokens failed: %v", err)
	}
	want := []string{"add-expense", "15/11/2026", "Almoço Executivo", "-45.90"}
	if len(tokens) != len(want) {
		t.Fatalf("expected %d tokens, got %d (%+v)", len(want), len(tokens), tokens)
	}
	for i := range want {
		if tokens[i] != want[i] {
			t.Errorf("token[%d] = %q, want %q", i, tokens[i], want[i])
		}
	}
}

func TestManagerCRUDAndExecute(t *testing.T) {
	database, err := db.OpenAndInit(":memory:", "blank")
	if err != nil {
		t.Fatalf("OpenAndInit failed: %v", err)
	}
	defer database.Close()

	// Cria tabela de lançamentos e popula dados (com datas ISO ou usando iso_date)
	_, err = database.Execute(`
CREATE TABLE lancamentos (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    data TEXT NOT NULL,
    descricao TEXT NOT NULL,
    valor REAL NOT NULL
);
INSERT INTO lancamentos (data, descricao, valor) VALUES
    ('2026-10-15', 'Outubro Fora do Range', 1000.00),
    ('2026-11-05', 'Salario Novembro', 5000.00),
    ('2026-11-12', 'Aluguel Novembro', -1500.00),
    ('2026-11-20', 'Supermercado', -600.00);
`)
	if err != nil {
		t.Fatalf("failed to seed lancamentos: %v", err)
	}

	mgr := NewManager(database)

	getBalanceSQL := `
SELECT
    printf('%.2f', COALESCE(SUM(CASE WHEN valor > 0 THEN valor ELSE 0 END), 0)) AS "Total Entradas",
    printf('%.2f', COALESCE(SUM(CASE WHEN valor < 0 THEN ABS(valor) ELSE 0 END), 0)) AS "Total Saidas",
    printf('%.2f', COALESCE(SUM(valor), 0)) AS "Saldo Periodo"
FROM lancamentos
WHERE iso_date(data) >= ?
  AND iso_date(data) <= ?;
`
	if err := mgr.Add("get-balance", getBalanceSQL, "Resumo de entradas e saídas por período"); err != nil {
		t.Fatalf("Add(get-balance) failed: %v", err)
	}

	// Executa get-balance 01/11/2026 01/12/2026
	res, err := mgr.Execute("get-balance", []string{"01/11/2026", "01/12/2026"})
	if err != nil {
		t.Fatalf("Execute(get-balance) failed: %v", err)
	}
	if len(res.Rows) != 1 {
		t.Fatalf("expected 1 summary row, got %d", len(res.Rows))
	}
	if res.Rows[0][0] != "5000.00" || res.Rows[0][1] != "2100.00" || res.Rows[0][2] != "2900.00" {
		t.Errorf("unexpected balance result: %+v", res.Rows[0])
	}

	// Testa Update
	updatedSQL := `SELECT COUNT(*) AS "Qtd" FROM lancamentos WHERE iso_date(data) BETWEEN ? AND ?;`
	if err := mgr.Update("get-balance", updatedSQL, "Contagem no período"); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	res2, err := mgr.Execute("get-balance", []string{"01/11/2026", "01/12/2026"})
	if err != nil {
		t.Fatalf("Execute after Update failed: %v", err)
	}
	if res2.Rows[0][0] != "3" {
		t.Errorf("expected count 3 after update, got %q", res2.Rows[0][0])
	}

	// Testa List
	list, err := mgr.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("List failed: err=%v, len=%d", err, len(list))
	}

	// Testa Remove
	if err := mgr.Remove("get-balance"); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}
	gone, err := mgr.Get("get-balance")
	if err != nil || gone != nil {
		t.Errorf("expected get-balance to be nil after Remove, got %+v (err=%v)", gone, err)
	}
}
