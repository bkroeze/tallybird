package cmd

import (
	"github.com/spf13/cobra"
	"tallybird/internal/models"
)

var (
	listStartDate string
	listEndDate   string
	listLastDays  int
	listLastHours int
)

var listCmd = &cobra.Command{
	Use:   "list [topic]",
	Short: "Show tallies with entries in selected period",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		req := models.ListRequest{}

		if len(args) == 1 {
			req.Topic = &args[0]
		}

		if cmd.Flags().Changed("startdate") {
			req.StartDate = &listStartDate
		}

		if cmd.Flags().Changed("enddate") {
			req.EndDate = &listEndDate
		}

		if cmd.Flags().Changed("lastdays") {
			req.LastDays = &listLastDays
		}

		if cmd.Flags().Changed("lasthours") {
			req.LastHours = &listLastHours
		}

		if cfg.UseNATS {
			tallies, err := natsClient.List(req)
			if err != nil {
				return err
			}
			return outputResult(tallies)
		}

		tallies, err := dbConn.List(req)
		if err != nil {
			return err
		}

		return outputResult(tallies)
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().StringVar(&listStartDate, "startdate", "", "Start date (YYMMDD)")
	listCmd.Flags().StringVar(&listEndDate, "enddate", "", "End date (YYMMDD)")
	listCmd.Flags().IntVar(&listLastDays, "lastdays", 0, "Last N days")
	listCmd.Flags().IntVar(&listLastHours, "lasthours", 0, "Last N hours")
}
