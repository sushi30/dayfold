package main

import (
	"log"
	"os"
	"path/filepath"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/spf13/cobra"
	"github.com/sushi30/dayfold/backend/internal/feedmcp"
	_ "github.com/sushi30/dayfold/backend/pb_migrations"
)

func main() {
	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: "./pb_data"})
	var prototype string
	app.RootCmd.PersistentFlags().StringVar(&prototype, "prototype", "", "HTML prototype to serve at the root URL")
	app.OnServe().BindFunc(func(event *core.ServeEvent) error {
		if prototype != "" {
			files := os.DirFS(filepath.Dir(prototype))
			name := filepath.Base(prototype)
			event.Router.GET("/{$}", func(request *core.RequestEvent) error {
				return request.FileFS(files, name)
			})
		}
		return event.Next()
	})
	app.RootCmd.AddCommand(&cobra.Command{
		Use:   "mcp",
		Short: "Serve read-only feed tools over standard input and output",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := app.RunAppMigrations(); err != nil {
				return err
			}
			return feedmcp.Run(cmd.Context(), app)
		},
	})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
