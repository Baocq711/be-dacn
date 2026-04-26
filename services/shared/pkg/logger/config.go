package logger

import (
	"fmt"
	"log/slog"
	"strings"
)

type Env string

const (
	EnvDevelopment Env = "development"
	EnvProduction  Env = "production"
	EnvTest        Env = "test"
)

type Config struct {
	ServiceName string
	Env         Env
	Level       string

	Console ConsoleConfig
	File    FileConfig
}

type ConsoleConfig struct {
	Enabled     bool
	Pretty      bool
	EnableColor bool
}

type FileConfig struct {
	Enabled          bool
	Dir              string
	MaxSizeMB        int64
	MaxAgeDays       int
	SplitByLevel     bool
	CompressOldFiles bool
}

func (c Config) Normalize() (Config, slog.Level, error) {
	if strings.TrimSpace(c.ServiceName) == "" {
		return c, 0, fmt.Errorf("service name is required")
	}

	if c.Env == "" {
		c.Env = EnvDevelopment
	}

	level, err := ParseLevel(c.Level)
	if err != nil {
		return c, 0, err
	}

	if c.Env == EnvProduction && level < slog.LevelInfo {
		level = slog.LevelInfo
	}

	if c.Env == EnvProduction {
		c.Console.Pretty = false
	}

	if c.File.Enabled {
		if strings.TrimSpace(c.File.Dir) == "" {
			return c, 0, fmt.Errorf("file.dir is required when file logging is enabled")
		}
		if c.File.MaxSizeMB <= 0 {
			c.File.MaxSizeMB = 100
		}
		if c.File.MaxAgeDays <= 0 {
			c.File.MaxAgeDays = 7
		}
	}

	return c, level, nil
}

func IsProduction(env Env) bool {
	return env == EnvProduction
}
