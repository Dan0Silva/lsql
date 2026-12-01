package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const (
	AppDirName     = "lsql"
	ConfigFileName = "config.json"
	DefaultDBName  = "lsql.db"
	DefaultTheme   = "amber"
)

// Config armazena as preferências persistentes do usuário no sistema.
type Config struct {
	DBPath string `json:"db_path"`
	Theme  string `json:"theme"`
}

// ConfigDir retorna o diretório de configuração (~/.config/lsql).
func ConfigDir() (string, error) {
	baseDir, err := os.UserConfigDir()
	if err != nil {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "", err
		}
		baseDir = filepath.Join(home, ".config")
	}
	return filepath.Join(baseDir, AppDirName), nil
}

// ConfigFilePath retorna o caminho completo do arquivo ~/.config/lsql/config.json.
func ConfigFilePath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ConfigFileName), nil
}

// DefaultDBPath retorna o caminho padrão pré-preenchido para o Wizard: /home/USER/Documents/lsql.db.
func DefaultDBPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return DefaultDBName
	}
	return filepath.Join(home, "Documents", DefaultDBName)
}

// ExpandPath converte "~/" no início do caminho para o diretório home do usuário e limpa o path.
func ExpandPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if strings.HasPrefix(p, "~/") || p == "~" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if p == "~" {
				return home
			}
			return filepath.Join(home, p[2:])
		}
	}
	return filepath.Clean(p)
}

// Exists verifica se o arquivo de configuração no caminho informado (ou padrão se vazio) já existe.
func Exists(customConfigPath string) (bool, error) {
	path := customConfigPath
	if path == "" {
		var err error
		path, err = ConfigFilePath()
		if err != nil {
			return false, err
		}
	}
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return !info.IsDir(), nil
}

// Load lê o arquivo de configuração do disco.
func Load(customConfigPath string) (*Config, error) {
	path := customConfigPath
	if path == "" {
		var err error
		path, err = ConfigFilePath()
		if err != nil {
			return nil, err
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if cfg.Theme == "" {
		cfg.Theme = DefaultTheme
	}
	cfg.DBPath = ExpandPath(cfg.DBPath)
	return &cfg, nil
}

// Save grava a configuração no disco, criando o diretório pai se necessário.
func Save(cfg *Config, customConfigPath string) error {
	if cfg == nil {
		return errors.New("config cannot be nil")
	}
	path := customConfigPath
	if path == "" {
		var err error
		path, err = ConfigFilePath()
		if err != nil {
			return err
		}
	}

	if cfg.Theme == "" {
		cfg.Theme = DefaultTheme
	}
	cfg.DBPath = ExpandPath(cfg.DBPath)

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	return os.WriteFile(path, data, 0o644)
}
