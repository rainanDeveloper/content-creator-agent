package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/spf13/cobra"

	agentpkg "github.com/rainanmj/content-creator-agent/internal/agent"
	assetspkg "github.com/rainanmj/content-creator-agent/internal/assets"
	dbpkg "github.com/rainanmj/content-creator-agent/internal/db"
	"github.com/rainanmj/content-creator-agent/internal/editor"
	"github.com/rainanmj/content-creator-agent/internal/profile"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Start an interactive content creation session",
	RunE:  runCreate,
}

func init() {
	rootCmd.AddCommand(createCmd)
}

func runCreate(_ *cobra.Command, _ []string) error {
	if cfg.APIKey == "" {
		return fmt.Errorf("ANTHROPIC_API_KEY is not set — add it to a .env file or export it in your shell")
	}

	sqldb, err := dbpkg.Open(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer sqldb.Close()

	company, err := profile.GetCompany(sqldb)
	if err != nil {
		return err
	}
	if company == nil {
		return fmt.Errorf("no company profile found — run 'content-creator init' first")
	}

	channels, err := profile.ListChannels(sqldb, company.ID)
	if err != nil {
		return err
	}

	assetList, err := assetspkg.Scan(sqldb, cfg.AssetsPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: asset scan failed: %v\n", err)
	}

	assetDB := func() []dbpkg.Asset {
		list, _ := assetspkg.List(sqldb)
		return list
	}

	client := anthropic.NewClient(option.WithAPIKey(cfg.APIKey))

	dispatcher := editor.NewDispatcher()
	caps := dispatcher.Available()
	if !caps["imagemagick"] {
		fmt.Println("Note: ImageMagick not found — image editing tools disabled.")
	}
	if !caps["ffmpeg"] {
		fmt.Println("Note: FFmpeg not found — video editing tools disabled.")
	}

	a := agentpkg.New(client, company, channels, assetList, dispatcher)
	return a.Run(context.Background(), assetDB)
}
