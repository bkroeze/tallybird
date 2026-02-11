package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
	"tallybird/internal/models"
)

var (
	addJSON      string
	addEventDate string
)

var addCmd = &cobra.Command{
	Use:   "add <topic> [value]",
	Short: "Increment a counter by value (default 1)",
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		topic := args[0]
		value := 1

		if len(args) == 2 {
			v, err := strconv.Atoi(args[1])
			if err != nil {
				return fmt.Errorf("invalid value: %w", err)
			}
			value = v
		}

		req := models.AddRequest{
			Topic: topic,
			Value: value,
		}

		if addEventDate != "" {
			req.EventDate = &addEventDate
		}

		if addJSON != "" {
			req.JSON = &addJSON
		}

		if cfg.UseNATS {
			tally, err := natsClient.Add(req)
			if err != nil {
				return err
			}
			return outputResult(tally)
		}

		tally, err := dbConn.Add(req)
		if err != nil {
			return err
		}

		return outputResult(tally)
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringVar(&addJSON, "json", "", "JSON data to save with event")
	addCmd.Flags().StringVar(&addEventDate, "eventdate", "", "Event date (YY-MM-DD HH:MM:SS)")
}
