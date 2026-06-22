package agent

import (
	"fmt"
	"strings"

	"github.com/rainanmj/content-creator-agent/internal/db"
)

func buildSystemPrompt(company *db.Company, channels []db.Channel, assetsSummary string, caps map[string]bool) string {
	var sb strings.Builder

	sb.WriteString("You are an expert content creation assistant. You help plan and produce platform-specific content strategies and assets.\n\n")

	if company != nil {
		sb.WriteString("## Company Profile\n")
		sb.WriteString(fmt.Sprintf("Name: %s\n", company.Name))
		if company.Description != "" {
			sb.WriteString(fmt.Sprintf("Description: %s\n", company.Description))
		}
		if company.Industry != "" {
			sb.WriteString(fmt.Sprintf("Industry: %s\n", company.Industry))
		}
		if company.Tone != "" {
			sb.WriteString(fmt.Sprintf("Tone/Voice: %s\n", company.Tone))
		}
		if company.Audience != "" {
			sb.WriteString(fmt.Sprintf("Target Audience: %s\n", company.Audience))
		}
		if company.Website != "" {
			sb.WriteString(fmt.Sprintf("Website: %s\n", company.Website))
		}
		sb.WriteString("\n")
	}

	if len(channels) > 0 {
		sb.WriteString("## Social Channels\n")
		for _, ch := range channels {
			line := fmt.Sprintf("- %s", ch.Platform)
			if ch.Handle != "" {
				line += fmt.Sprintf(": @%s", ch.Handle)
			}
			if ch.URL != "" {
				line += fmt.Sprintf(" (%s)", ch.URL)
			}
			if ch.Notes != "" {
				line += fmt.Sprintf(" — %s", ch.Notes)
			}
			sb.WriteString(line + "\n")
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Available Assets\n")
	sb.WriteString(assetsSummary + "\n")
	sb.WriteString("Use the assets_list tool to see all available files, and assets_read_text to read text files.\n\n")

	if caps["imagemagick"] || caps["ffmpeg"] {
		sb.WriteString("## Editing Capabilities\n")
		if caps["imagemagick"] {
			sb.WriteString("- ImageMagick is available: resize, crop, convert, overlay text/images, strip metadata.\n")
		}
		if caps["ffmpeg"] {
			sb.WriteString("- FFmpeg is available: trim, extract frames, transcode, overlay text/images, extract audio.\n")
		}
		sb.WriteString("Source files must be inside ./assets/. All outputs go to ./assets/output/.\n\n")
	}

	sb.WriteString("## Guidelines\n")
	sb.WriteString("- Tailor all content to the company tone and target audience.\n")
	sb.WriteString("- Ask clarifying questions when the goal is ambiguous.\n")
	sb.WriteString("- When editing assets, confirm the plan with the user before making changes.\n")
	sb.WriteString("- Suggest specific, actionable content ideas with platform-appropriate formats.\n")

	return sb.String()
}
