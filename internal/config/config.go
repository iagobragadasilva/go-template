// Package config turns flags, environment variables, a config file and
// defaults into one typed Config. The rest of the program receives that
// struct and never talks to viper.
//
// A setting is looked up in this order, the first one found wins:
//
//  1. a command line flag            --port 9000
//  2. an environment variable        APP_TEMPLATE_PORT=9000
//  3. the config file                port: 9000
//  4. the default below
//
// The config file is ./config.yaml or, when there is none, the one in the
// user's config dir (see UserFile), which the program creates on its first run.
//
// To add a setting: a field in Config, a default in Load, the same value in
// default.yaml and, if it should be a flag, one line in cmd plus one in the
// flags table.
package config

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const (
	// AppName names the binary, the config dir and the database file.
	AppName = "app-template"
	// EnvPrefix starts every environment variable: APP_TEMPLATE_PORT.
	EnvPrefix = "APP_TEMPLATE"
)

// Config is every setting of the program.
type Config struct {
	// File is the config file the settings came from, or "" when there is none.
	File string `mapstructure:"-"`

	Address string `mapstructure:"address"`
	Port    int    `mapstructure:"port"`
	// DataDir is where the program keeps its files, the database among them.
	DataDir  string   `mapstructure:"data_dir"`
	Log      Log      `mapstructure:"log"`
	Database Database `mapstructure:"database"`
}

// Log is how the program writes its log.
type Log struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

// Database is where the data lives.
type Database struct {
	// DSN replaces the default SQLite file in DataDir when set.
	DSN string `mapstructure:"dsn"`
}

// flags maps a setting to the flag that can set it.
var flags = map[string]string{
	"address":    "address",
	"port":       "port",
	"data_dir":   "data-dir",
	"log.level":  "log-level",
	"log.format": "log-format",
}

// Load reads the configuration. fs is the flag set of the command being run;
// flags it does not have are simply not consulted.
func Load(fs *pflag.FlagSet) (*Config, error) {
	v := viper.New()
	v.SetDefault("address", "127.0.0.1")
	v.SetDefault("port", 8080)
	v.SetDefault("data_dir", defaultDataDir())
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "text")
	v.SetDefault("database.dsn", "")

	// log.level is read from APP_TEMPLATE_LOG_LEVEL.
	v.SetEnvPrefix(EnvPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	file := ""
	if fs != nil {
		if f := fs.Lookup("config"); f != nil {
			file = f.Value.String()
		}
	}
	if file != "" {
		v.SetConfigFile(file)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		if dir, err := os.UserConfigDir(); err == nil {
			v.AddConfigPath(filepath.Join(dir, AppName))
		}
	}
	if err := v.ReadInConfig(); err != nil {
		// No file is fine unless the user pointed at one.
		var missing viper.ConfigFileNotFoundError
		if file != "" || !errors.As(err, &missing) {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	if fs != nil {
		for key, name := range flags {
			// Only a flag the user actually typed overrides the rest.
			if f := fs.Lookup(name); f != nil && f.Changed {
				if err := v.BindPFlag(key, f); err != nil {
					return nil, err
				}
			}
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	cfg.File = v.ConfigFileUsed()
	dir, err := expandHome(cfg.DataDir)
	if err != nil {
		return nil, fmt.Errorf("data_dir: %w", err)
	}
	cfg.DataDir = dir
	return &cfg, cfg.validate()
}

func (c *Config) validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535, got %d", c.Port)
	}
	if _, err := c.level(); err != nil {
		return err
	}
	if c.Log.Format != "text" && c.Log.Format != "json" {
		return fmt.Errorf("log format must be text or json, got %q", c.Log.Format)
	}
	return nil
}

func (c *Config) level() (slog.Level, error) {
	var l slog.Level
	if err := l.UnmarshalText([]byte(c.Log.Level)); err != nil {
		return l, fmt.Errorf("log level must be debug, info, warn or error, got %q", c.Log.Level)
	}
	return l, nil
}

// Logger builds the program's logger, writing to w.
func (c *Config) Logger(w io.Writer) *slog.Logger {
	level, _ := c.level()
	opts := &slog.HandlerOptions{Level: level}
	if c.Log.Format == "json" {
		return slog.New(slog.NewJSONHandler(w, opts))
	}
	return slog.New(slog.NewTextHandler(w, opts))
}

// DSN is the database connection string: the configured one, or a SQLite file
// in the data dir opened the way SQLite likes to be used by a server (WAL so
// readers do not block the writer, a wait instead of an immediate "database
// is locked", and foreign keys enforced).
func (c *Config) DSN() string {
	if c.Database.DSN != "" {
		return c.Database.DSN
	}
	return "file:" + filepath.Join(c.DataDir, AppName+".db") +
		"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(10000)&_pragma=foreign_keys(1)"
}
