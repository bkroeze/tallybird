package cmd

import (
	"github.com/spf13/cobra"
	"tallybird/internal/models"
)

var (
	viewStartDate string
	viewEndDate   string
	viewLastDays  int
	viewLastHours int
)

var viewCmd = &cobra.Command{
	Use:   "view <topic>",
	Short: "View the current tally for a topic",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		req := models.ViewRequest{
			Topic: args[0],
		}

		if cmd.Flags().Changed("startdate") {
			req.StartDate = &viewStartDate
		}

		if cmd.Flags().Changed("enddate") {
			req.EndDate = &viewEndDate
		}

		if cmd.Flags().Changed("lastdays") {
			req.LastDays = &viewLastDays
		}

		if cmd.Flags().Changed("lasthours") {
			req.LastHours = &viewLastHours
		}

		if cfg.UseNATS {
			result, err := natsClient.View(req)
			if err != nil {
				return err
			}
			return outputResult(result)
		}

		result, err := dbConn.View(req)
		if err != nil {
			return err
		}

		return outputResult(result)
	},
}

func init() {
	rootCmd.AddCommand(viewCmd)
	viewCmd.Flags().StringVar(&viewStartDate, "startdate", "", "Start date (YYMMDD)")
	viewCmd.Flags().StringVar(&viewEndDate, "enddate", "", "End date (YYMMDD)")
	viewCmd.Flags().IntVar(&viewLastDays, "lastdays", 0, "Last N days")
	viewCmd.Flags().IntVar(&viewLastHours, "lasthours", 0, "Last N hours")
}
