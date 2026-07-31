package targets

import (
	"fmt"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

const (
	TargetsKey = "target"
)

type DBEngine string

const (
	MySQL    DBEngine = "mysql"
	Postgres DBEngine = "postgres"
	SQLite   DBEngine = "SQLite"
)

func (dbe DBEngine) IsValid() bool {
	switch dbe {
	case MySQL, Postgres, SQLite:
		return true
	}
	return false
}

type Targets struct {
	Targets []Target `mapstructure:"targets" json:"targets" yaml:"targets"`
}

type Target struct {
	TargetID string   `mapstructure:"targetID" json:"targetID" yaml:"targetID"`
	Type     DBEngine `mapstructure:"type" json:"type" yaml:"type"`
	// one of
	// DSN
	DSN string `mapstructure:"dsn"  json:"dsn" yaml:"dsn"`
}

func FromFile(targetsFile string) (*Targets, error) {
	if _, err := os.Stat(targetsFile); err != nil {
		return nil, err
	}

	cfg := viper.New()
	cfg.SetConfigFile(targetsFile)
	err := cfg.ReadInConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to read targets file: %w", err)
	}

	validate := validator.New()
	if err := validate.Struct(cfg); err != nil {
		return nil, fmt.Errorf("invalid targets file: %w", err)
	}
	targets := &Targets{}
	err = cfg.Unmarshal(targets)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal: %w", err)
	}
	return targets, nil
}
