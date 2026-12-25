// Package cmd is the command line. Each command lives in its own file and
// registers itself on root in an init function: to add one, copy version.go.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/capikit/app-template/internal/config"
)

var root = &cobra.Command{
	Use:   config.AppName,
	Short: "A Go service with an API, a database and a web front end in one binary",
	// Errors are printed once, by Execute; usage is not dumped on every failure.
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute runs the command line and exits non-zero on failure.
func Execute(version string) {
	root.Version = version
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func init() {
	// Flags every command accepts. Their values reach the code through
	// config.Load, never by reading the flag directly.
	f := root.PersistentFlags()
	f.String("config", "", "config file (default: ./config.yaml, then ~/.config/"+config.AppName+"/config.yaml, created on the first run)")
	f.String("data-dir", "", "directory for the database and other files (default: ~/.local/share/"+config.AppName+")")
	f.String("log-level", "", "debug, info, warn or error (default: info)")
	f.String("log-format", "", "text or json (default: text)")
}

// loadConfig reads the configuration for a command. On the first run there is
// no config file anywhere, so it leaves one with the defaults in the user's
// config dir, ready to be edited.
func loadConfig(cmd *cobra.Command) (*config.Config, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil || cfg.File != "" {
		return cfg, err
	}
	log := cfg.Logger(cmd.ErrOrStderr())
	path, err := config.CreateUserFile()
	if err != nil {
		// The defaults work without a file, so this is no reason to stop.
		log.Warn("could not create the config file, using the defaults", "error", err)
		return cfg, nil
	}
	cfg.File = path
	log.Info("config file created", "path", path)
	return cfg, nil
}
