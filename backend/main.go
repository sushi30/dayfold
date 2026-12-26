package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"github.com/spf13/cobra"
	"github.com/sushi30/dayfold/backend/internal/feedmcp"
	_ "github.com/sushi30/dayfold/backend/pb_migrations"
)

func main() {
	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: "./pb_data"})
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
