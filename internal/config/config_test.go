package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

func flagSet(t *testing.T, args ...string) *pflag.FlagSet {
	t.Helper()
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.String("config", "", "")
	fs.String("address", "", "")
	fs.Int("port", 0, "")
	fs.String("data-dir", "", "")
	fs.String("log-level", "", "")
	fs.String("log-format", "", "")
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	return fs
}

// isolate gives a test an empty working folder and an empty home, so that it
// neither reads nor writes the config file of whoever runs it.
func isolate(t *testing.T) (home string) {
	t.Helper()
	t.Chdir(t.TempDir())
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	return home
}

// The order that matters: flag, then environment, then file, then default.
func TestLoadPrecedence(t *testing.T) {
	isolate(t)
	file := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(file, []byte("port: 7001\naddress: 0.0.0.0\nlog:\n  level: warn\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(flagSet(t))
	if err != nil || cfg.Port != 8080 || cfg.Address != "127.0.0.1" || cfg.Log.Level != "info" {
		t.Fatalf("defaults: %+v, %v", cfg, err)
	}

	cfg, err = Load(flagSet(t, "--config", file))
	if err != nil || cfg.Port != 7001 || cfg.Address != "0.0.0.0" || cfg.Log.Level != "warn" {
		t.Fatalf("file over defaults: %+v, %v", cfg, err)
	}

	t.Setenv(EnvPrefix+"_PORT", "7002")
	t.Setenv(EnvPrefix+"_LOG_LEVEL", "debug")
	cfg, err = Load(flagSet(t, "--config", file))
	if err != nil || cfg.Port != 7002 || cfg.Log.Level != "debug" || cfg.Address != "0.0.0.0" {
		t.Fatalf("environment over file: %+v, %v", cfg, err)
	}

	cfg, err = Load(flagSet(t, "--config", file, "--port", "7003"))
	if err != nil || cfg.Port != 7003 || cfg.Log.Level != "debug" {
		t.Fatalf("flag over environment: %+v, %v", cfg, err)
	}
}

func TestLoadRejectsBadValues(t *testing.T) {
	isolate(t)
	for name, args := range map[string][]string{
		"port":         {"--port", "70000"},
		"log level":    {"--log-level", "loud"},
		"log format":   {"--log-format", "xml"},
		"missing file": {"--config", "/does/not/exist.yaml"},
	} {
		if _, err := Load(flagSet(t, args...)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestDSN(t *testing.T) {
	c := &Config{DataDir: "data"}
	if got := c.DSN(); !strings.HasPrefix(got, "file:data/"+AppName+".db?") || !strings.Contains(got, "foreign_keys(1)") {
		t.Fatalf("default DSN = %q", got)
	}
	c.Database.DSN = "file:other.db"
	if got := c.DSN(); got != "file:other.db" {
		t.Fatalf("configured DSN = %q", got)
	}
}
