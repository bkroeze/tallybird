package cmd

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
	"tallybird/internal/config"
	"tallybird/internal/db"
	"tallybird/internal/models"
	tallynats "tallybird/internal/nats"
)

var (
	dbFlag      string
	natsFlag    string
	jsonFlag    bool
	logFileFlag string

	cfg        *config.Config
	dbConn     *db.DB
	natsClient *tallynats.Client
)

var rootCmd = &cobra.Command{
	Use:   "tallybird",
	Short: "A CLI tool to quickly tally things and query those tallies",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		cfg, err = config.Load(dbFlag, natsFlag, fmt.Sprintf("%t", jsonFlag), logFileFlag)
		if err != nil {
			return err
		}

		if err := setupLogging(); err != nil {
			return err
		}

		if cfg.UseDB {
			dbConn, err = db.New(cfg.DBURL)
			if err != nil {
				return err
			}
		}

		if cfg.UseNATS {
			natsClient, err = tallynats.NewClient(cfg.NATSServer)
			if err != nil {
				return err
			}
		}

		return nil
	},
	PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
		if dbConn != nil {
			dbConn.Close()
		}
		if natsClient != nil {
			natsClient.Close()
		}
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&dbFlag, "db", "", "Database URL (overrides TALLYBIRD_DB env)")
	rootCmd.PersistentFlags().StringVar(&natsFlag, "nats", "", "NATS server URL (overrides TALLYBIRD_NATS_SERVER env)")
	rootCmd.PersistentFlags().BoolVar(&jsonFlag, "json", false, "Output results as JSON")
	rootCmd.PersistentFlags().StringVar(&logFileFlag, "log-file", "", "Log file path (overrides TALLYBIRD_LOG_FILE env)")
}

func setupLogging() error {
	var writer *os.File
	var err error

	if cfg.LogFile != "" {
		writer, err = os.OpenFile(cfg.LogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return fmt.Errorf("failed to open log file: %w", err)
		}
	} else {
		writer = os.Stderr
	}

	logger := slog.New(slog.NewJSONHandler(writer, nil))
	slog.SetDefault(logger)

	return nil
}

func outputResult(data interface{}) error {
	if cfg.JSONOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(data)
	}
	return outputText(data)
}

func outputText(data interface{}) error {
	switch v := data.(type) {
	case *models.Tally:
		fmt.Printf("ID: %d\n", v.ID)
		fmt.Printf("Topic: %s\n", v.Topic)
		fmt.Printf("Change: %d\n", v.Change)
		fmt.Printf("Event Date: %s\n", v.EventDate.Format("2006-01-02 15:04:05"))
		fmt.Printf("Create Date: %s\n", v.CreateDate.Format("2006-01-02 15:04:05"))
		if v.JSONData != nil {
			fmt.Printf("JSON Data: %s\n", *v.JSONData)
		}
	case []models.Tally:
		if len(v) == 0 {
			fmt.Println("No records found")
			return nil
		}
		fmt.Printf("%-8s %-30s %-10s %-20s\n", "ID", "Topic", "Change", "Event Date")
		fmt.Println(string(make([]byte, 70, 70)))
		for _, t := range v {
			fmt.Printf("%-8d %-30s %-10d %-20s\n", t.ID, t.Topic, t.Change, t.EventDate.Format("2006-01-02 15:04:05"))
		}
	case *models.ViewResponse:
		fmt.Printf("Topic: %s\n", v.Topic)
		fmt.Printf("Total: %d\n", v.Total)
	default:
		fmt.Printf("%+v\n", data)
	}
	return nil
}
