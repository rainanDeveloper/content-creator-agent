package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	dbpkg "github.com/rainanmj/content-creator-agent/internal/db"
	"github.com/rainanmj/content-creator-agent/internal/profile"
)

var profileCmd = &cobra.Command{
	Use:   "profile",
	Short: "View or edit your company profile",
}

var profileShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Print the current company profile and channels",
	RunE: func(_ *cobra.Command, _ []string) error {
		sqldb, err := dbpkg.Open(cfg.DBPath)
		if err != nil {
			return err
		}
		defer sqldb.Close()

		summary, err := profile.Summary(sqldb)
		if err != nil {
			return err
		}
		fmt.Print(summary)
		return nil
	},
}

var profileEditCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit the company profile (re-runs the setup wizard)",
	RunE:  runInit,
}

func init() {
	rootCmd.AddCommand(profileCmd)
	profileCmd.AddCommand(profileShowCmd)
	profileCmd.AddCommand(profileEditCmd)
}
