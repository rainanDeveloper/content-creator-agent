package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	dbpkg "github.com/rainanmj/content-creator-agent/internal/db"
	"github.com/rainanmj/content-creator-agent/internal/profile"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Set up your company profile and social channels",
	RunE:  runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(_ *cobra.Command, _ []string) error {
	sqldb, err := dbpkg.Open(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer sqldb.Close()

	scanner := bufio.NewScanner(os.Stdin)

	ask := func(question, current string) string {
		if current != "" {
			fmt.Printf("%s [%s]: ", question, current)
		} else {
			fmt.Printf("%s: ", question)
		}
		scanner.Scan()
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			return current
		}
		return line
	}

	fmt.Println("=== Content Creator — Setup ===\n")

	company, err := profile.GetCompany(sqldb)
	if err != nil {
		return err
	}
	if company == nil {
		company = &dbpkg.Company{}
	}

	fmt.Println("Company Profile (press Enter to keep existing value):")
	company.Name        = ask("Company name", company.Name)
	company.Description = ask("Description", company.Description)
	company.Industry    = ask("Industry", company.Industry)
	company.Tone        = ask("Tone/Voice (e.g. professional, casual, playful)", company.Tone)
	company.Audience    = ask("Target audience", company.Audience)
	company.Website     = ask("Website", company.Website)

	if company.Name == "" {
		return fmt.Errorf("company name is required")
	}

	if err := profile.SaveCompany(sqldb, company); err != nil {
		return fmt.Errorf("saving company: %w", err)
	}
	fmt.Println("\nCompany profile saved.")

	fmt.Println("\nSocial Media Channels (press Enter to skip a platform):")
	platforms := []string{"Instagram", "YouTube", "TikTok", "LinkedIn", "Twitter/X", "Facebook"}
	for _, platform := range platforms {
		handle := ask(fmt.Sprintf("%s handle (e.g. @mycompany)", platform), "")
		if handle == "" {
			continue
		}
		url   := ask(fmt.Sprintf("%s URL", platform), "")
		notes := ask(fmt.Sprintf("%s notes (optional)", platform), "")
		ch := &dbpkg.Channel{
			CompanyID: company.ID,
			Platform:  platform,
			Handle:    handle,
			URL:       url,
			Notes:     notes,
		}
		if err := profile.AddChannel(sqldb, ch); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not save %s channel: %v\n", platform, err)
		}
	}

	fmt.Println("\nSetup complete. Run 'content-creator create' to start a session.")
	return nil
}
