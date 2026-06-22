package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/rainanmj/content-creator-agent/internal/assets"
	"github.com/rainanmj/content-creator-agent/internal/db"
	"github.com/rainanmj/content-creator-agent/internal/editor"
)

const maxTokens = 4096

// Agent orchestrates a content creation session with Claude.
type Agent struct {
	client     anthropic.Client
	dispatcher *editor.Dispatcher
	tools      []anthropic.ToolUnionParam
	system     string
	messages   []anthropic.MessageParam
}

// New creates an Agent with the given company context and asset snapshot.
func New(client anthropic.Client, company *db.Company, channels []db.Channel, assetList []db.Asset, dispatcher *editor.Dispatcher) *Agent {
	caps := dispatcher.Available()
	tools := ToolDefinitions(caps["imagemagick"], caps["ffmpeg"])
	system := buildSystemPrompt(company, channels, assets.Summary(assetList), caps)
	return &Agent{
		client:     client,
		dispatcher: dispatcher,
		tools:      tools,
		system:     system,
	}
}

// Chat sends a user message and runs the tool loop until Claude returns a final text reply.
func (a *Agent) Chat(ctx context.Context, userMessage string, assetDB func() []db.Asset) (string, error) {
	a.messages = append(a.messages, anthropic.NewUserMessage(anthropic.NewTextBlock(userMessage)))

	for {
		resp, err := a.client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:     anthropic.ModelClaudeOpus4_8,
			MaxTokens: maxTokens,
			System:    []anthropic.TextBlockParam{{Text: a.system}},
			Tools:     a.tools,
			Messages:  a.messages,
		})
		if err != nil {
			return "", fmt.Errorf("API error: %w", err)
		}

		a.messages = append(a.messages, resp.ToParam())

		if resp.StopReason != anthropic.StopReasonToolUse {
			var sb strings.Builder
			for _, block := range resp.Content {
				if tb, ok := block.AsAny().(anthropic.TextBlock); ok {
					sb.WriteString(tb.Text)
				}
			}
			return sb.String(), nil
		}

		var toolResults []anthropic.ContentBlockParamUnion
		for _, block := range resp.Content {
			switch variant := block.AsAny().(type) {
			case anthropic.ToolUseBlock:
				var input map[string]any
				if err := json.Unmarshal([]byte(variant.JSON.Input.Raw()), &input); err != nil {
					input = map[string]any{}
				}
				result := a.handleTool(variant.Name, input, assetDB)
				content := result.Output
				isError := result.Error != ""
				if isError {
					content = result.Error
				}
				toolResults = append(toolResults, anthropic.NewToolResultBlock(block.ID, content, isError))
			}
		}

		if len(toolResults) > 0 {
			a.messages = append(a.messages, anthropic.NewUserMessage(toolResults...))
		}
	}
}

// handleTool routes tool calls to the appropriate handler.
func (a *Agent) handleTool(name string, input map[string]any, assetDB func() []db.Asset) editor.Result {
	switch name {
	case "assets_list":
		list := assetDB()
		if len(list) == 0 {
			return editor.Result{Output: "No assets found."}
		}
		var sb strings.Builder
		for _, asset := range list {
			sb.WriteString(fmt.Sprintf("[%s] %s — %s\n", asset.Type, asset.Filename, asset.Path))
		}
		return editor.Result{Output: sb.String()}

	case "assets_read_text":
		path, _ := input["path"].(string)
		clean := filepath.Clean(path)
		if filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
			return editor.Result{Error: "path must be relative to the project directory"}
		}
		content, err := assets.ReadText(path)
		if err != nil {
			return editor.Result{Error: fmt.Sprintf("failed to read %s: %v", path, err)}
		}
		return editor.Result{Output: content}

	default:
		return a.dispatcher.Dispatch(name, input)
	}
}

// Run starts an interactive CLI session, looping until the user exits.
func (a *Agent) Run(ctx context.Context, assetDB func() []db.Asset) error {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Content creator agent ready. Describe what you want to create.")
	fmt.Println("Type 'quit' or press Ctrl+D to exit.\n")

	for {
		fmt.Print("You: ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line == "quit" || line == "exit" {
			fmt.Println("Goodbye!")
			break
		}

		response, err := a.Chat(ctx, line, assetDB)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n\n", err)
			continue
		}

		fmt.Printf("\nAssistant: %s\n\n", response)
	}

	return scanner.Err()
}
