package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/chaindead/telegram-mcp/internal/config"
	"github.com/chaindead/telegram-mcp/internal/tg"
	"github.com/invopop/jsonschema"

	mcp "github.com/metoro-io/mcp-golang"
	"github.com/metoro-io/mcp-golang/transport/stdio"
	"github.com/urfave/cli/v3"
)

func serve(ctx context.Context, cmd *cli.Command) error {
	cfg, err := config.Load(cmd.String("config-dir"))
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	appID := cmp.Or(int(cmd.Int("api-id")), cfg.APIID)
	if appID == 0 {
		return errors.New("API ID is not set: run telegram-mcp init, or pass --api-id or TG_API_ID")
	}
	storage, err := serverStorage(cmd, cfg)
	if err != nil {
		return err
	}
	dryRun := cmd.Bool("dry")

	if schemaURL := cmd.String("schema-version"); schemaURL != "" {
		jsonschema.Version = schemaURL
	}

	if _, err := os.Stat(storage.Path()); err != nil {
		return fmt.Errorf("session file not found, run telegram-mcp auth: %w", err)
	}

	server := mcp.NewServer(stdio.NewStdioServerTransport())
	client := tg.New(appID, "", storage, cmd.String("download-dir"))

	if dryRun {
		return runChecks(client)
	}

	if err := registerTools(server, client); err != nil {
		return err
	}

	if err := server.Serve(); err != nil {
		return fmt.Errorf("serve: %w", err)
	}

	<-ctx.Done()

	return nil
}

func registerTools(server *mcp.Server, client *tg.Client) error {
	for _, tool := range []struct {
		name        string
		description string
		handler     any
	}{
		{"tg_me", "Get current telegram account info", client.GetMe},
		{"tg_dialogs", "Get list of telegram dialogs (chats, channels, users)", client.GetDialogs},
		{"tg_topics", "Get list of topics in a telegram dialog marked as forum", client.GetTopics},
		{"tg_dialog", "Get messages of telegram dialog, or of one forum topic in it. " +
			"The first page, without offset, also has the unsent draft from there, if any; one with empty text has only media or a reply. " +
			"When draft_unknown is set, the draft could not be read and there may be one. " +
			"Text that the user is typing right now may be missed: only drafts already synced by their app are seen", client.GetHistory},
		{"tg_message", "Get a single message in full, such as one that came truncated from tg_dialog or tg_search", client.GetMessage},
		{"tg_send", "Save a draft message in dialog, or in one forum topic of it, for the user to send. " +
			"A different draft already there, even one with only media or a reply, is kept: " +
			"success is then false, with the reason and that draft in the answer. Only replace overwrites or clears it. " +
			"When the current draft can't be read, the call fails and saves nothing. " +
			"Text that the user is typing right now may be missed: only drafts already synced by their app are seen", client.SendDraft},
		{"tg_download", "Download the document or photo attached to a message, returning the local path", client.Download},
		{"tg_transcribe", "Transcribe a voice or round video message; call again for the full text when the result is pending", client.Transcribe},
		{"tg_read", "Mark dialog messages as read", client.ReadHistory},
		{"tg_search", "Search messages by text in all dialogs, or in one dialog or forum topic when its name is given", client.Search},
	} {
		if err := server.RegisterTool(tool.name, tool.description, tool.handler); err != nil {
			return fmt.Errorf("register tool %s: %w", tool.name, err)
		}
	}

	return nil
}

// checkChannel is the public @telegram news channel, not the verified
// "Telegram" service chat: that one holds login codes, which must not reach
// the log.
const checkChannel = "telegram"

func runChecks(client *tg.Client) error {
	answer, err := client.GetMe(tg.EmptyArguments{})
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}

	reportCheck("GetMe", answer)

	answer, err = client.GetDialogs(tg.DialogsArguments{Offset: "", OnlyUnread: true})
	if err != nil {
		return fmt.Errorf("get dialogs: %w", err)
	}

	reportCheck("GetDialogs", answer)

	answer, err = client.GetHistory(tg.HistoryArguments{Name: checkChannel})
	if err != nil {
		return fmt.Errorf("get channel history: %w", err)
	}

	reportCheck("GetHistory", answer)

	answer, err = client.Search(tg.SearchArguments{Name: checkChannel, Query: "Telegram"})
	if err != nil {
		return fmt.Errorf("search channel: %w", err)
	}

	reportCheck("Search", answer)

	testUser := os.Getenv("TG_TEST_USERNAME")
	if testUser == "" {
		notice("TG_TEST_USERNAME is not set, skipping the SendDraft and ReadHistory checks")

		return nil
	}

	answer, err = client.SendDraft(tg.DraftArguments{Name: testUser, Text: "test draft"})
	if err != nil {
		notice("Check SendDraft: FAIL: %v", err)
	} else {
		reportDraftCheck(answer)
	}

	answer, err = client.ReadHistory(tg.ReadArguments{Name: testUser})
	if err != nil {
		notice("Check ReadHistory: FAIL: %v", err)
	} else {
		reportCheck("ReadHistory", answer)
	}

	return nil
}

// reportDraftCheck keeps the text of the user's own draft out of the log.
func reportDraftCheck(answer *mcp.ToolResponse) {
	var rsp tg.DraftResponse
	if err := json.Unmarshal([]byte(answer.Content[0].TextContent.Text), &rsp); err != nil {
		notice("Check SendDraft: FAIL: %v", err)

		return
	}
	if !rsp.Success {
		notice("Check SendDraft: REFUSED: %s", rsp.Reason)

		return
	}

	reportCheck("SendDraft", answer)
}

// reportCheck prints the answer to stdout, which carries nothing else
// without the MCP server.
func reportCheck(name string, answer *mcp.ToolResponse) {
	notice("Check %s: OK", name)
	fmt.Println(answer.Content[0].TextContent.Text)
}
