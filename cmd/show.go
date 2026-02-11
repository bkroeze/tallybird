package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"tallybird/internal/models"
)

var showCmd = &cobra.Command{
	Use:   "show <ids>",
	Short: "Show detailed entries for ID or IDs (comma-separated)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		idStrs := strings.Split(args[0], ",")
		ids := make([]int64, 0, len(idStrs))

		for _, idStr := range idStrs {
			idStr = strings.TrimSpace(idStr)
			if idStr == "" {
				continue
			}
			id, err := strconv.ParseInt(idStr, 10, 64)
			if err != nil {
				return fmt.Errorf("invalid ID: %s", idStr)
			}
			ids = append(ids, id)
		}

		if len(ids) == 0 {
			return fmt.Errorf("no valid IDs provided")
		}

		req := models.ShowRequest{IDs: ids}

		if cfg.UseNATS {
			tallies, err := natsClient.Show(req)
			if err != nil {
				return err
			}
			return outputResult(tallies)
		}

		tallies, err := dbConn.Show(req.IDs)
		if err != nil {
			return err
		}

		return outputResult(tallies)
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
}
