[![](https://badge.mcpx.dev?type=server 'MCP Server')](https://github.com/punkpeye/awesome-mcp-servers?tab=readme-ov-file#communication)
[![](https://img.shields.io/badge/OS_Agnostic-Works_Everywhere-purple)](https://github.com/chaindead/telegram-mcp?tab=readme-ov-file#installation)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Visitors](https://api.visitorbadge.io/api/visitors?path=https%3A%2F%2Fgithub.com%2Fchaindead%2Ftelegram-mcp&label=Visitors&labelColor=%23d9e3f0&countColor=%23697689&style=flat&labelStyle=none)](https://visitorbadge.io/status?path=https%3A%2F%2Fgithub.com%2Fchaindead%2Ftelegram-mcp)

# Telegram MCP server

The server is a bridge between the Telegram API and the AI assistants and is based on the [Model Context Protocol](https://modelcontextprotocol.io).

> [!IMPORTANT]
> Ensure that you have read and understood the [Telegram API Terms of Service](https://core.telegram.org/api/terms) before using this server.
> Any misuse of the Telegram API may result in the suspension of your account.

## Table of Contents
- [What is MCP?](#what-is-mcp)
- [What does this server do?](#what-does-this-server-do)
  - [Capabilities](#capabilities)
  - [Prompt examples](#prompt-examples)
    - [Message Management](#message-management)
    - [Organization](#organization)
    - [Communication](#communication)
- [Installation](#installation)
  - [Homebrew](#homebrew)
  - [NPX](#npx)
  - [From Releases](#from-releases)
    - [MacOS](#macos)
    - [Linux](#linux)
    - [Windows](#windows)
  - [From Source](#from-source)
- [Configuration](#configuration)
  - [Authorization](#authorization)
  - [Client Configuration](#client-configuration)
  - [Config directory](#config-directory)
  - [JSON Schema Version](#json-schema-version)
  - [Download directory](#download-directory)
  - [Rich messages](#rich-messages)
  - [Voice transcription](#voice-transcription)
  - [Telegram links in Windows Terminal](#telegram-links-in-windows-terminal)
- [To-do](#to-do)

## What is MCP?

The Model Context Protocol (MCP) is a system that lets AI apps, like Claude Desktop or Cursor, connect to external tools and data sources. It gives a clear and safe way for AI assistants to work with local services and APIs while keeping the user in control.

## What does this server do?

### Capabilities

- [x] Get current account information (`tool: tg_me`)
- [x] List dialogs with unread counts and optional unread filter (`tool: tg_dialogs`)
- [x] List the topics of a forum dialog with unread counts (`tool: tg_topics`)
- [x] Mark dialog as read (`tool: tg_read`)
- [x] Retrieve messages from specific dialog or one of its forum topics, with message IDs and attachments' type, file name and size, optionally only those with a file, and the unsent [draft](#drafts) (`tool: tg_dialog`)
- [x] Read rich messages, with their headings, lists, tables and media, as Markdown (`tools: tg_dialog, tg_search, tg_message`)
- [x] Retrieve a single message in full (`tool: tg_message`)
- [x] Download the document or photo attached to a message (`tool: tg_download`)
- [x] Transcribe a voice or round video message with Telegram's own speech recognition (`tool: tg_transcribe`)
- [x] Search messages by text across all dialogs, or within one dialog or forum topic (`tool: tg_search`)
- [x] Send draft messages to any dialog or forum topic, keeping a different [draft](#drafts) already there unless told to replace it (`tool: tg_send`)

### Prompt examples

Here are some example prompts you can use with AI assistants:

#### Message Management
- "Check for any unread important messages in my Telegram"
- "Summarize all my unread Telegram messages"
- "Read and analyze my unread messages, prepare draft responses where needed"
- "Check non-critical unread messages and give me a brief overview"
- "Transcribe the latest voice messages in [chat] and summarize them"

#### Organization
- "Analyze my Telegram dialogs and suggest a folder structure"
- "Help me categorize my Telegram chats by importance"
- "Find all work-related conversations and suggest how to organize them"

#### Communication
- "Monitor specific chat for updates about [topic]"
- "Draft a polite response to the last message in [chat]"
- "Check if there are any unanswered questions in my chats"

## Installation

### Homebrew

You can install a binary release on macOS/Linux using brew:

```bash
# Install
brew install chaindead/tap/telegram-mcp

# Update
brew upgrade chaindead/tap/telegram-mcp
```

### NPX

You can run the latest version directly using npx (supports macOS, Linux, and Windows):

```bash
npx -y @chaindead/telegram-mcp
```

When using NPX, modify the standard commands and configuration as follows:

- [Authentication command](#authorization) becomes:
```bash
npx -y @chaindead/telegram-mcp auth ...
```

- [Claude MCP server configuration](#client-configuration) becomes:
```json
{
  "mcpServers": {
    "telegram": {
      "command": "npx",
      "args": ["-y", "@chaindead/telegram-mcp"]
    }
  }
}
```

For complete setup instructions, see [Authorization](#authorization) and [Client Configuration](#client-configuration).

### From Releases

#### MacOS

<details>

> **Note:** The commands below install to `/usr/local/bin`. To install elsewhere, replace `/usr/local/bin` with your preferred directory in your PATH.

First, download the archive for your architecture:

```bash
# For Intel Mac (x86_64)
curl -L -o telegram-mcp.tar.gz https://github.com/chaindead/telegram-mcp/releases/latest/download/telegram-mcp_Darwin_x86_64.tar.gz

# For Apple Silicon (M1/M2)
curl -L -o telegram-mcp.tar.gz https://github.com/chaindead/telegram-mcp/releases/latest/download/telegram-mcp_Darwin_arm64.tar.gz
```

Then install the binary:

```bash
# Extract the binary
sudo tar xzf telegram-mcp.tar.gz -C /usr/local/bin

# Make it executable
sudo chmod +x /usr/local/bin/telegram-mcp

# Clean up
rm telegram-mcp.tar.gz
```
</details>

#### Linux
<details>

> **Note:** The commands below install to `/usr/local/bin`. To install elsewhere, replace `/usr/local/bin` with your preferred directory in your PATH.

First, download the archive for your architecture:

```bash
# For x86_64 (64-bit)
curl -L -o telegram-mcp.tar.gz https://github.com/chaindead/telegram-mcp/releases/latest/download/telegram-mcp_Linux_x86_64.tar.gz

# For ARM64
curl -L -o telegram-mcp.tar.gz https://github.com/chaindead/telegram-mcp/releases/latest/download/telegram-mcp_Linux_arm64.tar.gz
```

Then install the binary:

```bash
# Extract the binary
sudo tar xzf telegram-mcp.tar.gz -C /usr/local/bin

# Make it executable
sudo chmod +x /usr/local/bin/telegram-mcp

# Clean up
rm telegram-mcp.tar.gz
```
</details>

#### Windows

<details>

#### Windows
1. Download the latest release for your architecture:
   - [Windows x64](https://github.com/chaindead/telegram-mcp/releases/latest/download/telegram-mcp_Windows_x86_64.zip)
   - [Windows ARM64](https://github.com/chaindead/telegram-mcp/releases/latest/download/telegram-mcp_Windows_arm64.zip)
2. Extract the `.zip` file
3. Add the extracted directory to your PATH or move `telegram-mcp.exe` to a directory in your PATH
</details>

### From Source

Requirements:
- Go 1.25 or later
- GOBIN in PATH

```bash
go install github.com/chaindead/telegram-mcp@latest
```

## Configuration

### Authorization

Before you can use the server, you need to connect to the Telegram API.

1. Get the API ID and hash from [Telegram API](https://my.telegram.org/auth)
2. Store them:

   ```bash
   telegram-mcp init
   ```

   `init` asks for the API ID and the API hash, showing the hash as asterisks, and saves both to `~/.telegram-mcp/config.toml`.
   The hash is encrypted with a key that `init` keeps in the OS keychain. Where there is no keychain, such as on a headless Linux
   or in a container, `init` prints the key instead: set it as `TG_SECRET_KEY` wherever telegram-mcp runs.

   > __Note:__
   > This step is optional: `auth` asks the same questions when `config.toml` has no answers. `--api-id` (`TG_API_ID`)
   > and `--api-hash` (`TG_API_HASH`) answer them upfront and override `config.toml`, for `init` and `auth` alike

3. Log in:
   > __Note:__
   > If you have 2FA enabled, `auth` asks for the password. `--password <2fa_password>` skips the question,
   > but leaves the password in shell history and the process list

   >  __Note:__
   > To log in again although the session still works, add --new

   ```bash
   telegram-mcp auth --phone <your-phone-number>
   ```

   📩 Enter the code you received from Telegram to connect to the API.

   > __Note:__
   > If the code never arrives, replace `--phone <your-phone-number>` with `--qr`
   > and scan the QR code in Telegram on your phone: Settings → Devices → Link Desktop Device

   `auth` saves the session encrypted, next to `config.toml`: see [Config directory](#config-directory).
   A `session.json` left by an earlier version gets encrypted too, and `auth` offers to delete the unencrypted original.

4. Done! Please give this project a ⭐️ to support its development.

### Client Configuration

Example of Configuring Claude Desktop to recognize the Telegram MCP server.

The server reads the API ID from `config.toml`. Without one, set `TG_API_ID` in `env`: the API hash is used by `init` and `auth` alone.

1. Open the Claude Desktop configuration file:
    - in MacOS, the configuration file is located at `~/Library/Application Support/Claude/claude_desktop_config.json`
    - in Windows, the configuration file is located at `%APPDATA%\Claude\claude_desktop_config.json`

   > __Note:__
   > You can also find claude_desktop_config.json inside the settings of Claude Desktop app

2. Add the server configuration
   
   for Claude desktop:
   ```json
    {
      "mcpServers": {
        "telegram": {
          "command": "telegram-mcp",
          "env": {
            "PATH": "<path_to_telegram-mcp_binary_dir>",
            "HOME": "<path_to_your_home_directory"
          }
        }
      }
    }
   ```

   for Cursor:
    ```json
    {
      "mcpServers": {
        "telegram-mcp": {
          "command": "telegram-mcp"
        }
      }
    }
    ```

### Config directory

telegram-mcp keeps its files in `~/.telegram-mcp`, or wherever `--config-dir` (`TG_CONFIG_DIR`) points:

| File | Contents | Written by |
|------|----------|------------|
| `config.toml` | `api_id`; `api_hash`, encrypted; `default_account`, the user ID of the account the server uses | `init`, `auth` |
| `<user id>.session.age` | The account's Telegram session, encrypted: whoever decrypts it can use the account | `auth`, then the server as Telegram updates the session |

Both are encrypted with an [age](https://age-encryption.org) key that `init` keeps in the OS keychain, or in `TG_SECRET_KEY` where there is no keychain.
Losing the key costs another `init` and `auth`. To read a file by hand, save the key to a file and run `age -d -i <key file> <file>`.

The server still runs on an unencrypted `session.json` of an earlier version, warning about it, until `init` or `auth` encrypts it.
`--session` (`TG_SESSION_PATH`) points the server at such a file explicitly.

### JSON Schema Version

Some MCP clients (e.g. VS Code) do not support JSON Schema Draft 2020-12 and will reject tools that use it. You can override the JSON Schema version by setting the `--schema-version` flag or the `TG_SCHEMA_VERSION` environment variable.

Common values:
| Version | URL |
|---------|-----|
| Draft-07 (recommended for VS Code) | `https://json-schema.org/draft-07/schema#` |
| Draft 2020-12 (default) | `https://json-schema.org/draft/2020-12/schema` |

### Download directory

`tg_download` saves documents and photos to `telegram-mcp` in the system temp directory, one subdirectory per dialog, as `<message id>-<file name>`. Photos have no name of their own and become `<message id>-photo.jpg`, in the largest size Telegram keeps. Set another place with the `--download-dir` flag or the `TG_DOWNLOAD_DIR` environment variable. Treat what lands there as untrusted: anyone in the chat could have sent it.

### Drafts

`tg_send` saves nothing when the dialog or topic already has a different unsent draft, even one with only media or a reply: it answers with `success: false`, the reason, and the `text` and `when` of that draft. Pass `replace` to overwrite the draft, or to clear it with an empty text.

`tg_dialog` returns the `draft` of the dialog, or of the topic it is asked for, with the first page of messages only. If the draft can't be read, the messages still come, and `draft_unknown` says why.

The server sees only the drafts that your Telegram app has already synced, so text you are typing right now may be missing.

### Rich messages

[Rich messages](https://core.telegram.org/bots/api#rich-messages) come as Markdown in the message's `text`, in the dialect Telegram uses for them. Photos and files inside appear as links such as `![photo](tg://photo?id=<id>)`, which `tg_download` can't fetch yet. Telegram may send only part of a long rich message: it is then marked `truncated`, and `tg_message` returns the whole text.

### Voice transcription

`tg_transcribe` takes a message that `tg_dialog` reports with media type `voice` or `round_video`, and waits up to 40 seconds for Telegram to finish. A longer transcription comes back partial, marked `pending`: call the tool again for the full text. When recognition fails, Telegram says so in the text itself: `Error during transcription.` Without Telegram Premium, Telegram allows only a few short transcriptions a week; `trial` in the response tells how many are left and when the count resets.

### Telegram links in Windows Terminal

Assistants running in a terminal, such as Claude Code, can link straight to a chat or message with `tg://resolve?domain=<chat>&post=<id>`. Windows Terminal asks for confirmation before opening any link that is not `http`, `https` or `file`. To open `tg://` links without the prompt, add the scheme to the global `safeUriSchemes` setting in Windows Terminal's `settings.json` (version 1.24.11321 or later):

```json
"safeUriSchemes": ["tg"]
```

## To-do

- [ ] Report each message's number of reactions in `tg_dialog`
- [ ] Report the full list of reactions in `tg_message` on request
- [ ] Download the photos and files inside rich messages with `tg_download`
- [ ] Address users without a username by ID, like `cht[id]` and `chn[id:hash]`: `tg_dialogs` gives them no `name`, so `tg_dialog`, `tg_read` and `tg_send` can't reach them
- [ ] Split the core out of the server, so larger MCP servers can embed it, including ones that serve over HTTP
- [ ] Low priority: retry and rate-limit on Telegram's flood-wait errors, e.g. with gotd's `floodwait` and `ratelimit` middleware

Under consideration:

- Sending messages for real next to drafts, including photos and files
- Marking the read-only tools with `readOnlyHint`, which needs a move to the official `modelcontextprotocol/go-sdk`: `metoro-io/mcp-golang` can't express tool annotations
- Multi-account support: see the [design notes](docs/multi-account.md)
