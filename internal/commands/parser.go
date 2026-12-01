package commands

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ParseCLITokens divide uma linha de comando em tokens respeitando argumentos entre aspas
// simples ('texto com espaco') ou duplas ("texto com espaco").
func ParseCLITokens(line string) ([]string, error) {
	var (
		tokens   []string
		current  strings.Builder
		inToken  bool
		quoteChr rune
		escaped  bool
	)

	for _, r := range line {
		if escaped {
			current.WriteRune(r)
			escaped = false
			inToken = true
			continue
		}

		if r == '\\' && quoteChr != '\'' {
			escaped = true
			continue
		}

		if quoteChr != 0 {
			if r == quoteChr {
				quoteChr = 0
			} else {
				current.WriteRune(r)
			}
			continue
		}

		if r == '\'' || r == '"' {
			quoteChr = r
			inToken = true
			continue
		}

		if unicode.IsSpace(r) {
			if inToken {
				tokens = append(tokens, current.String())
				current.Reset()
				inToken = false
			}
			continue
		}

		current.WriteRune(r)
		inToken = true
	}

	if quoteChr != 0 {
		return nil, fmt.Errorf("aspas (%c) não fechadas nos argumentos do comando", quoteChr)
	}

	if inToken {
		tokens = append(tokens, current.String())
	}

	return tokens, nil
}

// NormalizeArgValue converte datas em formato brasileiro 'dd/mm/yyyy' automaticamente para 'yyyy-mm-dd'
// para que filtros SQLite como `BETWEEN ? AND ?` ou `>= ?` funcionem em ordem cronológica real.
// Caso o usuário queira forçar a string literal 'dd/mm/yyyy' sem conversão, pode usar a função SQL `br_date(?)`.
func NormalizeArgValue(arg string) any {
	trimmed := strings.TrimSpace(arg)
	if len(trimmed) == 10 && trimmed[2] == '/' && trimmed[5] == '/' {
		if t, err := time.Parse("02/01/2006", trimmed); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return arg
}

// AnalyzePlaceholders inspeciona uma query SQL (ignorando literais entre aspas e comentários)
// e retorna a quantidade esperada de argumentos que o usuário deve informar na linha de comando.
func AnalyzePlaceholders(query string) int {
	_, expected, _ := rewriteAndBind(query, nil, true)
	return expected
}

// PrepareParameterizedQuery valida os argumentos passados pelo usuário para um comando customizado,
// converte placeholders posicionais (`?`) e numerados (`$1`, `$2`, `?1`, `?2`) de cima para baixo
// em placeholders `?` puros do SQLite e retorna a query pronta + a lista ordenada de valores para o bind.
func PrepareParameterizedQuery(query string, rawArgs []string) (string, []any, error) {
	expected := AnalyzePlaceholders(query)
	if len(rawArgs) != expected {
		return "", nil, fmt.Errorf(
			"o comando espera %d parâmetro(s), mas recebeu %d",
			expected, len(rawArgs),
		)
	}

	rewritten, _, bindArgs := rewriteAndBind(query, rawArgs, false)
	return rewritten, bindArgs, nil
}

// rewriteAndBind percorre a query SQL de cima para baixo, ignorando strings e comentários,
// e substitui `?`, `$N` ou `?N` por `?`, montando o slice de parâmetros na ordem exata de execução.
func rewriteAndBind(query string, rawArgs []string, dryRun bool) (string, int, []any) {
	runes := []rune(query)
	n := len(runes)

	var (
		out             strings.Builder
		bindValues      []any
		positionalIndex = 0 // 0-based para cada '?' não-numerado encontrado de cima para baixo
		maxRequired     = 0
	)

	i := 0
	for i < n {
		ch := runes[i]

		// 1. Comentário de linha: -- ...
		if ch == '-' && i+1 < n && runes[i+1] == '-' {
			for i < n && runes[i] != '\n' {
				out.WriteRune(runes[i])
				i++
			}
			continue
		}

		// 2. Comentário de bloco: /* ... */
		if ch == '/' && i+1 < n && runes[i+1] == '*' {
			out.WriteRune(runes[i])
			out.WriteRune(runes[i+1])
			i += 2
			for i < n {
				if runes[i] == '*' && i+1 < n && runes[i+1] == '/' {
					out.WriteRune(runes[i])
					out.WriteRune(runes[i+1])
					i += 2
					break
				}
				out.WriteRune(runes[i])
				i++
			}
			continue
		}

		// 3. String literal entre aspas simples ('...') ou identificador ("...")
		if ch == '\'' || ch == '"' {
			quote := ch
			out.WriteRune(ch)
			i++
			for i < n {
				c := runes[i]
				out.WriteRune(c)
				i++
				if c == quote {
					// Aspas escapadas estilo SQL ('')
					if i < n && runes[i] == quote {
						out.WriteRune(runes[i])
						i++
						continue
					}
					break
				}
			}
			continue
		}

		// 4. Placeholder numerado '$1', '$2'... ou '?1', '?2'...
		if (ch == '$' || ch == '?') && i+1 < n && unicode.IsDigit(runes[i+1]) {
			j := i + 1
			for j < n && unicode.IsDigit(runes[j]) {
				j++
			}
			numStr := string(runes[i+1 : j])
			idx, err := strconv.Atoi(numStr)
			if err == nil && idx >= 1 {
				if idx > maxRequired {
					maxRequired = idx
				}
				out.WriteRune('?')
				if !dryRun && idx-1 < len(rawArgs) {
					bindValues = append(bindValues, NormalizeArgValue(rawArgs[idx-1]))
				}
				i = j
				continue
			}
		}

		// 5. Placeholder posicional puro '?' (ordem de cima para baixo)
		if ch == '?' {
			argIdx := positionalIndex
			positionalIndex++
			if positionalIndex > maxRequired {
				maxRequired = positionalIndex
			}
			out.WriteRune('?')
			if !dryRun && argIdx < len(rawArgs) {
				bindValues = append(bindValues, NormalizeArgValue(rawArgs[argIdx]))
			}
			i++
			continue
		}

		out.WriteRune(ch)
		i++
	}

	return out.String(), maxRequired, bindValues
}
