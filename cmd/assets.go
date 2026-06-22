package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	assetspkg "github.com/rainanmj/content-creator-agent/internal/assets"
	dbpkg "github.com/rainanmj/content-creator-agent/internal/db"
)

var assetsCmd = &cobra.Command{
	Use:   "assets",
	Short: "Manage project assets",
}

var assetsScanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan the assets folder and index all files",
	RunE: func(_ *cobra.Command, _ []string) error {
		sqldb, err := dbpkg.Open(cfg.DBPath)
		if err != nil {
			return err
		}
		defer sqldb.Close()

		list, err := assetspkg.Scan(sqldb, cfg.AssetsPath)
		if err != nil {
			return err
		}
		fmt.Printf("Indexed %d asset(s):\n", len(list))
		for _, a := range list {
			fmt.Printf("  [%s] %s\n", a.Type, a.Filename)
		}
		return nil
	},
}

var assetsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all indexed assets",
	RunE: func(_ *cobra.Command, _ []string) error {
		sqldb, err := dbpkg.Open(cfg.DBPath)
		if err != nil {
			return err
		}
		defer sqldb.Close()

		list, err := assetspkg.List(sqldb)
		if err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Println("No assets indexed. Run 'content-creator assets scan' first.")
			return nil
		}
		for _, a := range list {
			fmt.Printf("[%s] %s\n", a.Type, a.Filename)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(assetsCmd)
	assetsCmd.AddCommand(assetsScanCmd)
	assetsCmd.AddCommand(assetsListCmd)
}
