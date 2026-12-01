package wizard

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalizeDBPath(t *testing.T) {
	defPath := "/home/user/Documents/lsql.db"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "empty uses default",
			input: "   ",
			want:  defPath,
		},
		{
			name:  "custom full path with extension",
			input: "/tmp/finances.db",
			want:  "/tmp/finances.db",
		},
		{
			name:  "custom path without extension appends .db",
			input: "/tmp/meu_banco",
			want:  "/tmp/meu_banco.db",
		},
		{
			name:  "directory trailing slash appends lsql.db",
			input: "/tmp/myfolder/",
			want:  filepath.Join("/tmp/myfolder", "lsql.db"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NormalizeDBPath(tc.input, defPath)
			if got != tc.want {
				t.Errorf("NormalizeDBPath(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseMode(t *testing.T) {
	validDefault := []string{"", "1", "default", "DEFAULT", "deafault", "d"}
	for _, in := range validDefault {
		mode, ok := ParseMode(in)
		if !ok || mode != ModeDefault {
			t.Errorf("ParseMode(%q) = (%q, %v), want (%q, true)", in, mode, ok, ModeDefault)
		}
	}

	validBlank := []string{"2", "blank", "BLANK", "b"}
	for _, in := range validBlank {
		mode, ok := ParseMode(in)
		if !ok || mode != ModeBlank {
			t.Errorf("ParseMode(%q) = (%q, %v), want (%q, true)", in, mode, ok, ModeBlank)
		}
	}

	if _, ok := ParseMode("invalid-option"); ok {
		t.Errorf("expected ParseMode('invalid-option') to return false")
	}
}

func TestRunWithIO(t *testing.T) {
	defaultPath := "/home/tester/Documents/lsql.db"

	// Simula o usuário apertando ENTER para aceitar o path padrão,
	// digitando uma opção inválida primeiro e depois escolhendo 'blank'.
	input := strings.NewReader("\ninvalido\nblank\n")
	var out bytes.Buffer

	res, err := RunWithIO(input, &out, defaultPath)
	if err != nil {
		t.Fatalf("RunWithIO failed: %v", err)
	}

	if res.DBPath != defaultPath {
		t.Errorf("expected DBPath %q, got %q", defaultPath, res.DBPath)
	}
	if res.Mode != ModeBlank {
		t.Errorf("expected Mode %q, got %q", ModeBlank, res.Mode)
	}
}
