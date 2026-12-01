-- ============================================================================
-- LSQL — Schema do Modelo Financeiro 'default' (Rascunho para Revisão)
-- ============================================================================
-- Convenções:
--   • Nomes de tabelas, colunas e tipos fixos em inglês.
--   • Conteúdo (nomes de instituições, contas, categorias, tags e descrições) em PT-BR.
--   • IDs em formato UUID v4 gerados automaticamente pelo próprio SQLite caso omitidos.
--   • Valores monetários armazenados como INTEGER em centavos (ex: R$ 102,45 -> 10245).
--   • Datas armazenadas como TEXT em formato ISO 'YYYY-MM-DD' (ex: '2026-12-01').
-- ============================================================================

PRAGMA foreign_keys = ON;

-- ----------------------------------------------------------------------------
-- 1. INSTITUTIONS
-- Instituições financeiras (ex: 'Nubank', 'C6 Bank', 'Itaú', 'Carteira')
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS institutions (
    id         TEXT PRIMARY KEY DEFAULT (
                   lower(hex(randomblob(4))) || '-' ||
                   lower(hex(randomblob(2))) || '-4' ||
                   substr(lower(hex(randomblob(2))), 2) || '-' ||
                   substr('89ab', abs(random()) % 4 + 1, 1) ||
                   substr(lower(hex(randomblob(2))), 2) || '-' ||
                   lower(hex(randomblob(6)))
               ),
    name       TEXT NOT NULL UNIQUE,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- ----------------------------------------------------------------------------
-- 2. ACCOUNTS
-- Contas conectadas a uma instituição (ex: 'Nubank Débito', 'Nubank Crédito', 'C6 Débito')
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS accounts (
    id                    TEXT PRIMARY KEY DEFAULT (
                              lower(hex(randomblob(4))) || '-' ||
                              lower(hex(randomblob(2))) || '-4' ||
                              substr(lower(hex(randomblob(2))), 2) || '-' ||
                              substr('89ab', abs(random()) % 4 + 1, 1) ||
                              substr(lower(hex(randomblob(2))), 2) || '-' ||
                              lower(hex(randomblob(6)))
                          ),
    institution_id        TEXT NOT NULL REFERENCES institutions(id) ON DELETE RESTRICT,
    name                  TEXT NOT NULL,
    type                  TEXT NOT NULL CHECK (type IN ('debit', 'credit', 'savings', 'investment', 'cash')),
    initial_balance_cents INTEGER NOT NULL DEFAULT 0,
    active                INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)),
    created_at            TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,

    UNIQUE (institution_id, name)
);

-- ----------------------------------------------------------------------------
-- 3. CATEGORIES
-- Categorias tipadas de entrada ('income') ou saída ('expense').
-- Ex: 'Salário' (income), 'Alimentação' (expense), 'Moradia' (expense).
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS categories (
    id         TEXT PRIMARY KEY DEFAULT (
                   lower(hex(randomblob(4))) || '-' ||
                   lower(hex(randomblob(2))) || '-4' ||
                   substr(lower(hex(randomblob(2))), 2) || '-' ||
                   substr('89ab', abs(random()) % 4 + 1, 1) ||
                   substr(lower(hex(randomblob(2))), 2) || '-' ||
                   lower(hex(randomblob(6)))
               ),
    name       TEXT NOT NULL,
    type       TEXT NOT NULL CHECK (type IN ('income', 'expense')),
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,

    UNIQUE (name, type),
    UNIQUE (id, type) -- Necessário para a chave estrangeira composta em transactions
);

-- ----------------------------------------------------------------------------
-- 4. TRANSACTIONS
-- Entradas ('income'), saídas ('expense') e transferências ('transfer').
--
-- Regras aplicadas diretamente no banco:
--   • expense  : exige source_account_id, destination_account_id NULL, category_id de 'expense'
--   • income   : exige source_account_id NULL, destination_account_id, category_id de 'income'
--   • transfer : exige source_account_id e destination_account_id (diferentes), category_id NULL
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS transactions (
    id                     TEXT PRIMARY KEY DEFAULT (
                               lower(hex(randomblob(4))) || '-' ||
                               lower(hex(randomblob(2))) || '-4' ||
                               substr(lower(hex(randomblob(2))), 2) || '-' ||
                               substr('89ab', abs(random()) % 4 + 1, 1) ||
                               substr(lower(hex(randomblob(2))), 2) || '-' ||
                               lower(hex(randomblob(6)))
                           ),
    type                   TEXT NOT NULL CHECK (type IN ('income', 'expense', 'transfer')),
    amount_cents           INTEGER NOT NULL CHECK (amount_cents > 0),
    description            TEXT NOT NULL,
    occurred_on            TEXT NOT NULL, -- Formato ISO: 'YYYY-MM-DD'
    source_account_id      TEXT REFERENCES accounts(id) ON DELETE RESTRICT,
    destination_account_id TEXT REFERENCES accounts(id) ON DELETE RESTRICT,
    category_id            TEXT,
    notes                  TEXT NOT NULL DEFAULT '',
    created_at             TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Impede cadastrar uma 'expense' com categoria 'income' (ex: Salário) e vice-versa.
    -- Quando category_id é NULL (transfer), o SQLite ignora a FK composta automaticamente.
    FOREIGN KEY (category_id, type) REFERENCES categories(id, type) ON DELETE RESTRICT,

    CHECK (
        (type = 'expense'  AND source_account_id IS NOT NULL AND destination_account_id IS NULL     AND category_id IS NOT NULL) OR
        (type = 'income'   AND source_account_id IS NULL     AND destination_account_id IS NOT NULL AND category_id IS NOT NULL) OR
        (type = 'transfer' AND source_account_id IS NOT NULL AND destination_account_id IS NOT NULL AND source_account_id != destination_account_id AND category_id IS NULL)
    )
);

-- ----------------------------------------------------------------------------
-- 5. TAGS
-- Sinalizadores extras de contexto (ex: 'fixo', 'reembolsavel', 'viagem', 'parcelado')
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS tags (
    id         TEXT PRIMARY KEY DEFAULT (
                   lower(hex(randomblob(4))) || '-' ||
                   lower(hex(randomblob(2))) || '-4' ||
                   substr(lower(hex(randomblob(2))), 2) || '-' ||
                   substr('89ab', abs(random()) % 4 + 1, 1) ||
                   substr(lower(hex(randomblob(2))), 2) || '-' ||
                   lower(hex(randomblob(6)))
               ),
    name       TEXT NOT NULL UNIQUE,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- ----------------------------------------------------------------------------
-- 6. TRANSACTION_TAGS
-- Tabela associativa N:N permitindo múltiplas tags por transação
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS transaction_tags (
    transaction_id TEXT NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
    tag_id         TEXT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (transaction_id, tag_id)
);

-- ----------------------------------------------------------------------------
-- ÍNDICES (Performance para relatórios mensais e consultas por conta/categoria)
-- ----------------------------------------------------------------------------
CREATE INDEX IF NOT EXISTS idx_transactions_occurred_on ON transactions(occurred_on);
CREATE INDEX IF NOT EXISTS idx_transactions_type_date   ON transactions(type, occurred_on);
CREATE INDEX IF NOT EXISTS idx_transactions_source      ON transactions(source_account_id);
CREATE INDEX IF NOT EXISTS idx_transactions_destination ON transactions(destination_account_id);
CREATE INDEX IF NOT EXISTS idx_transactions_category    ON transactions(category_id);

-- ----------------------------------------------------------------------------
-- VIEWS AUXILIARES (Leitura rápida com valores já formatados em R$)
-- ----------------------------------------------------------------------------
CREATE VIEW IF NOT EXISTS v_account_balances AS
SELECT
    a.id AS account_id,
    i.name AS institution,
    a.name AS account,
    a.type AS account_type,
    a.initial_balance_cents
        + COALESCE((SELECT SUM(t.amount_cents) FROM transactions t WHERE t.destination_account_id = a.id), 0)
        - COALESCE((SELECT SUM(t.amount_cents) FROM transactions t WHERE t.source_account_id = a.id), 0)
        AS balance_cents,
    printf('%.2f', (
        a.initial_balance_cents
        + COALESCE((SELECT SUM(t.amount_cents) FROM transactions t WHERE t.destination_account_id = a.id), 0)
        - COALESCE((SELECT SUM(t.amount_cents) FROM transactions t WHERE t.source_account_id = a.id), 0)
    ) / 100.0) AS balance_brl
FROM accounts a
JOIN institutions i ON i.id = a.institution_id;

CREATE VIEW IF NOT EXISTS v_transactions AS
SELECT
    t.id,
    t.occurred_on,
    t.type,
    t.description,
    t.amount_cents,
    printf('%.2f', t.amount_cents / 100.0) AS amount_brl,
    src.name AS source_account,
    dst.name AS destination_account,
    c.name AS category,
    COALESCE((
        SELECT GROUP_CONCAT(tg.name, ', ')
        FROM transaction_tags tt
        JOIN tags tg ON tg.id = tt.tag_id
        WHERE tt.transaction_id = t.id
    ), '') AS tags
FROM transactions t
LEFT JOIN accounts src ON src.id = t.source_account_id
LEFT JOIN accounts dst ON dst.id = t.destination_account_id
LEFT JOIN categories c ON c.id = t.category_id;
