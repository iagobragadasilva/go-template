package config

import (
	_ "embed"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// defaultFile is the config file a new user gets. It says the same as the
// defaults in Load: a test fails when the two disagree.
//
//go:embed default.yaml
var defaultFile []byte

// UserFile is where the config file of a user lives, which on Linux is
// ~/.config/app-template/config.yaml.
func UserFile() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, AppName, "config.yaml"), nil
}

// CreateUserFile writes the default config file at UserFile and returns its
// path. It never replaces a file that is already there: that is an error.
func CreateUserFile() (string, error) {
	path, err := UserFile()
	if err != nil {
		return "", err
	}
	// Closed to other users: a database password may end up in this file.
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	// O_EXCL is what refuses to open a file that exists.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}
	_, err = f.Write(defaultFile)
	if err := errors.Join(err, f.Close()); err != nil {
		os.Remove(path) // half a file is worse than none
		return "", err
	}
	return path, nil
}

// defaultDataDir is where the data lives when no setting says otherwise. On
// Linux that is ~/.local/share/app-template, the same from whatever folder the
// program is started.
func defaultDataDir() string {
	if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
		return filepath.Join(dir, AppName)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "data" // no home at all, as in a bare container: a folder right here
	}
	return filepath.Join(home, ".local", "share", AppName)
}

// expandHome turns ~/notes into /home/you/notes. The shell does that for what
// is typed in it, but nobody does it for a config file: the program would
// create a folder named "~".
func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, path[1:]), nil
}
