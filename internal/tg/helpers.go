package tg

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/gotd/td/tg"
	mcp "github.com/metoro-io/mcp-golang"
)

// messageResponse keeps <, > and & readable: Markdown is full of them, and
// the assistant sees the JSON as is.
func messageResponse(v any) (*mcp.ToolResponse, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, fmt.Errorf("marshal response: %w", err)
	}

	return mcp.NewToolResponse(mcp.NewTextContent(string(bytes.TrimSpace(buf.Bytes())))), nil
}

func getTitle(source any) string {
	var name string
	switch u := source.(type) {
	case *tg.User:
		name = u.FirstName
		if u.LastName != "" {
			name += " " + u.LastName
		}

	case *tg.Chat:
		name = u.Title
	case *tg.Channel:
		name = u.Title
	}

	return name
}

func getUsername(source any) string {
	var username string
	switch u := source.(type) {
	case *tg.User:
		username = u.Username
	case *tg.Chat:
		username = fmt.Sprintf("cht[%d]", u.ID)
	case *tg.Channel:
		username = u.Username
		if username == "" {
			username = fmt.Sprintf("chn[%d:%d]", u.ID, u.AccessHash)
		}
	}

	return username
}
