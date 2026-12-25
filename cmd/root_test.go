package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/capikit/app-template/internal/config"
)

// isolate gives a test an empty working folder and an empty home, and returns
// where the config file of that home would be.
func isolate(t *testing.T) (userFile string) {
	t.Helper()
	t.Chdir(t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	userFile, err := config.UserFile()
	if err != nil {
		t.Fatal(err)
	}
	return userFile
}

// load runs loadConfig as a command would and returns what it logged.
func load(t *testing.T, args ...string) (*config.Config, string) {
	t.Helper()
	var log bytes.Buffer
	c := &cobra.Command{Use: "test"}
	c.SetErr(&log)
	c.Flags().String("config", "", "")
	if err := c.Flags().Parse(args); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(c)
	if err != nil {
		t.Fatal(err)
	}
	return cfg, log.String()
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func missing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Errorf("%s should not have been created (%v)", path, err)
	}
}

func TestFirstRunCreatesTheConfigFile(t *testing.T) {
	path := isolate(t)

	cfg, log := load(t)
	if cfg.File != path || cfg.Port != 8080 || !strings.Contains(log, path) {
		t.Fatalf("first run: %+v, log %q", cfg, log)
	}

	// From then on the file is the user's: read, never written.
	write(t, path, "port: 9000\n")
	cfg, log = load(t)
	if cfg.File != path || cfg.Port != 9000 || log != "" {
		t.Fatalf("second run: %+v, log %q", cfg, log)
	}
}

func TestNoFileIsCreatedWhenThereIsOne(t *testing.T) {
	userFile := isolate(t)

	other := filepath.Join(t.TempDir(), "other.yaml")
	write(t, other, "port: 9001\n")
	if cfg, _ := load(t, "--config", other); cfg.File != other || cfg.Port != 9001 {
		t.Fatalf("--config: %+v", cfg)
	}
	missing(t, userFile)

	write(t, "config.yaml", "port: 9002\n")
	if cfg, _ := load(t); cfg.Port != 9002 {
		t.Fatalf("./config.yaml: %+v", cfg)
	}
	missing(t, userFile)
}

// A place that cannot be written to is no reason to stop: the program still
// has its defaults.
func TestRunsWithoutAConfigFile(t *testing.T) {
	t.Run("no permission", func(t *testing.T) {
		if os.Getuid() == 0 {
			t.Skip("root may write anywhere")
		}
		userFile := isolate(t)
		if err := os.Chmod(os.Getenv("HOME"), 0o500); err != nil {
			t.Fatal(err)
		}
		cfg, log := load(t)
		if cfg.File != "" || cfg.Port != 8080 || !strings.Contains(log, "could not create the config file") {
			t.Fatalf("%+v, log %q", cfg, log)
		}
		missing(t, userFile)
	})
	t.Run("no home", func(t *testing.T) {
		isolate(t)
		t.Setenv("HOME", "")
		if cfg, log := load(t); cfg.File != "" || cfg.Port != 8080 || !strings.Contains(log, "could not create the config file") {
			t.Fatalf("%+v, log %q", cfg, log)
		}
	})
	t.Run("broken link", func(t *testing.T) {
		userFile := isolate(t)
		if err := os.MkdirAll(filepath.Dir(userFile), 0o700); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(t.TempDir(), "gone.yaml")
		if err := os.Symlink(target, userFile); err != nil {
			t.Fatal(err)
		}
		if cfg, log := load(t); cfg.File != "" || !strings.Contains(log, "could not create the config file") {
			t.Fatalf("%+v, log %q", cfg, log)
		}
		missing(t, target)
	})
}
