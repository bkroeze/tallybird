package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"tallybird/internal/nats"
)

var serveCmd = &cobra.Command{
	Use:   "serve [bind-address]",
	Short: "Start the NATS server",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		natsURL := cfg.NATSServer
		if natsURL == "" && len(args) > 0 {
			natsURL = args[0]
		}

		if natsURL == "" {
			return fmt.Errorf("NATS server URL required. Set TALLYBIRD_NATS_SERVER env or provide as argument")
		}

		if !cfg.UseDB {
			return fmt.Errorf("serve command requires database configuration. Set TALLYBIRD_DB env or use --db flag")
		}

		server, err := nats.NewServer(natsURL, dbConn)
		if err != nil {
			return err
		}

		if err := server.Start(); err != nil {
			return err
		}

		fmt.Printf("Server started, listening on NATS at %s\n", natsURL)
		fmt.Println("Press Ctrl+C to stop")

		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		fmt.Println("\nShutting down...")
		server.Stop()

		return nil
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}
