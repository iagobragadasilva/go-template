package config

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"

	"github.com/spf13/viper"
)

func TestCreateUserFile(t *testing.T) {
	home := isolate(t)
	path, err := CreateUserFile()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".config", AppName, "config.yaml"); runtime.GOOS == "linux" && path != want {
		t.Fatalf("created %s, want %s", path, want)
	}
	for name, want := range map[string]fs.FileMode{path: 0o600, filepath.Dir(path): 0o700} {
		info, err := os.Stat(name)
		if err != nil || info.Mode().Perm() != want {
			t.Errorf("%s must be closed to other users: %v, %v", name, info.Mode().Perm(), err)
		}
	}
	if cfg, err := Load(nil); err != nil || cfg.File != path {
		t.Fatalf("the next run should read the new file: %+v, %v", cfg, err)
	}
}

func TestCreateUserFileNeverReplaces(t *testing.T) {
	isolate(t)
	path, err := CreateUserFile()
	if err != nil {
		t.Fatal(err)
	}
	mine := []byte("port: 9000\n")
	if err := os.WriteFile(path, mine, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateUserFile(); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("expected the file to be refused, got %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, mine) {
		t.Fatalf("the user's file changed: %q, %v", got, err)
	}
}

// Someone who gets the file and someone who does not must run the same program.
func TestDefaultFileMatchesDefaults(t *testing.T) {
	isolate(t)
	without, err := Load(nil)
	if err != nil || without.File != "" {
		t.Fatalf("no file expected yet: %+v, %v", without, err)
	}
	path, err := CreateUserFile()
	if err != nil {
		t.Fatal(err)
	}
	with, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	with.File = ""
	if *with != *without {
		t.Errorf("default.yaml says %+v, Load says %+v", *with, *without)
	}

	// The same after taking the # out of every setting, as the file tells
	// people to do. Only the dsn has no default to agree with.
	all := regexp.MustCompile(`(?m)^#(\w|  )`).ReplaceAll(defaultFile, []byte("$1"))
	if err := os.WriteFile(path, all, 0o600); err != nil {
		t.Fatal(err)
	}
	on, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	if on.Database.DSN == "" {
		t.Error("database.dsn is missing from default.yaml")
	}
	on.File, on.Database.DSN = "", ""
	if *on != *without {
		t.Errorf("default.yaml, all on, says %+v, Load says %+v", *on, *without)
	}

	// A setting missing from the file would pass the checks above.
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader(all)); err != nil {
		t.Fatal(err)
	}
	for key := range flags {
		if !v.IsSet(key) {
			t.Errorf("%s is missing from default.yaml", key)
		}
	}
}

func TestDataDir(t *testing.T) {
	home := isolate(t)
	check := func(name, want string, args ...string) {
		t.Helper()
		if cfg, err := Load(flagSet(t, args...)); err != nil || cfg.DataDir != want {
			t.Errorf("%s: got %+v, %v, want %s", name, cfg, err, want)
		}
	}
	standard := filepath.Join(home, ".local", "share", AppName)
	check("default", standard)
	t.Chdir(t.TempDir())
	check("default, started from another folder", standard)

	// No shell expands the ~ of a config file, nor the one after an =.
	check("~ in a flag", filepath.Join(home, "notes"), "--data-dir=~/notes")
	check("only ~", home, "--data-dir=~")
	file := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(file, []byte("data_dir: ~/notes\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	check("~ in the file", filepath.Join(home, "notes"), "--config", file)

	// Anything else is used as it was written.
	check("full path", "/srv/notes", "--data-dir", "/srv/notes")
	check("path from here", "notes", "--data-dir", "notes")
	check("~ inside a name", "a~/notes", "--data-dir", "a~/notes")

	t.Setenv("XDG_DATA_HOME", "/elsewhere")
	check("XDG_DATA_HOME", filepath.Join("/elsewhere", AppName))
	t.Setenv("XDG_DATA_HOME", "not/a/full/path")
	check("XDG_DATA_HOME that is not a full path", standard)

	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", "")
	check("no home", "data")
	if _, err := Load(flagSet(t, "--data-dir=~/notes")); err == nil {
		t.Error("~ without a home should be an error, not a folder named ~")
	}
}
