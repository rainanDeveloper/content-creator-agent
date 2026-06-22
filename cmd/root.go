package cmd

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"

	"github.com/rainanmj/content-creator-agent/internal/config"
)

var (
	cfg    *config.Config
	dbPath string
)

var rootCmd = &cobra.Command{
	Use:   "content-creator",
	Short: "AI-powered content creation assistant",
	Long:  "content-creator uses Claude AI to help create platform-specific content, manage company profiles, and edit media assets.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&dbPath, "db", "", "path to SQLite database (default: content-creator.db)")
}

func initConfig() {
	_ = godotenv.Load()
	cfg = config.Load()
	if dbPath != "" {
		cfg.DBPath = dbPath
	}
}
