package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/iagobragadasilva/go-template/internal/api"
	"github.com/iagobragadasilva/go-template/internal/config"
	"github.com/iagobragadasilva/go-template/internal/database"
	"github.com/iagobragadasilva/go-template/internal/notes"
	"github.com/iagobragadasilva/go-template/internal/server"
	"github.com/iagobragadasilva/go-template/internal/web"
)

func init() {
	c := &cobra.Command{
		Use:   "serve",
		Short: "Start the HTTP server (the API and the web front end)",
		Args:  cobra.NoArgs,
		RunE:  serve,
	}
	c.Flags().String("address", "", "address to listen on (default: 127.0.0.1)")
	c.Flags().Int("port", 0, "port to listen on (default: 8080)")
	root.AddCommand(c)
}

// serve is the composition root: the one place where the parts are built and
// handed to each other. Nothing below it creates its own dependencies.
func serve(cmd *cobra.Command, _ []string) error {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return err
	}
	log := cfg.Logger(os.Stderr)

	// Ctrl-C or a stop from the service manager cancels ctx; the server then
	// finishes the requests in flight before returning.
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(cfg.DSN())
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()
	applied, err := database.Migrate(ctx, db)
	if err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	for _, name := range applied {
		log.Info("migration applied", "name", name)
	}

	// Each subject is built from the inside out: storage, then rules, then
	// HTTP. Each piece receives the one before it.
	notesRepository := notes.NewSQLiteRepository(db)
	notesService := notes.NewService(notesRepository)
	notesHandler := notes.NewHandler(notesService, log)

	v1 := api.New(api.Deps{
		Log:     log,
		Version: root.Version,
		Ping:    db.PingContext,
		Notes:   notesHandler,
	})

	site, err := web.Handler(web.Files())
	if errors.Is(err, web.ErrNotBuilt) {
		log.Warn("serving the API only: " + err.Error())
		site = web.Placeholder()
	} else if err != nil {
		return err
	}
	srv := server.New(cfg, log, v1, site)
	return srv.Run(ctx)
}
