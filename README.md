# Teams TUI

A terminal user interface (TUI) application for Microsoft Teams, built with Go and Bubble Tea.

## Features

- View and send messages in 1-on-1 chats, group chats, and channels
- Mouse click support for navigation
- Real-time message polling
- Clean, modern terminal interface
- OAuth 2.0 authentication with token refresh

## Prerequisites

- Go 1.21 or later
- An Azure AD application registration with Microsoft Graph API permissions

## Setup

### 1. Azure AD App Registration

1. Go to [Azure Portal](https://portal.azure.com)
2. Navigate to **Azure Active Directory** > **App registrations**
3. Click **New registration**
4. Enter a name (e.g., "Teams TUI")
5. Select **Accounts in any organizational directory and personal Microsoft accounts**
6. Click **Register**

### 2. Configure API Permissions

1. In your app registration, go to **API permissions**
2. Click **Add a permission**
3. Select **Microsoft Graph**
4. Choose **Delegated permissions**
5. Add the following permissions:
   - `Chat.Read` - Read chats
   - `Chat.ReadWrite` - Send messages in chats
   - `ChannelMessage.Read.All` - Read channel messages
   - `ChannelMessage.Send` - Send messages in channels
6. Click **Add permissions**
7. Click **Grant admin consent** (if you have admin rights)

### 3. Enable Device Code Flow

1. Go to **Authentication** in your app registration
2. Under **Advanced settings**, enable **Allow public client flows**
3. Click **Save**

### 4. Get Your Client ID

1. In your app registration, go to **Overview**
2. Copy the **Application (client) ID**

### 5. Configure the Application

Create a configuration file at `~/.config/teams-tui/config.json`:

```json
{
  "client_id": "YOUR_CLIENT_ID_HERE",
  "tenant_id": "common",
  "token_path": "~/.config/teams-tui/token.json",
  "config_path": "~/.config/teams-tui/config.json"
}
```

Or set the `TEAMS_TUI_CLIENT_ID` environment variable:

```bash
export TEAMS_TUI_CLIENT_ID="YOUR_CLIENT_ID_HERE"
```

## Building

```bash
go build -o teams-tui .
```

## Running

```bash
./teams-tui
```

On first run, you'll be prompted to authenticate:
1. Visit the URL shown in the terminal
2. Enter the code displayed
3. Sign in with your Microsoft account
4. Grant permissions to the application

## Usage

### Keyboard Shortcuts

- `Enter` - Send message (when input is focused)
- `Esc` - Toggle focus between input and chat list
- `q` or `Ctrl+C` - Quit
- Arrow keys - Navigate chat list
- Mouse wheel - Scroll messages
- Mouse click - Select chat in sidebar

### Navigation

- Use arrow keys or mouse clicks to select chats in the sidebar
- Messages are displayed in the main area
- Type your message in the input field at the bottom
- Press Enter to send

## Project Structure

```
teams-tui/
├── main.go          # Application entry point
├── config/          # Configuration management
├── auth/            # OAuth 2.0 authentication
├── graph/           # Microsoft Graph API client
├── models/          # Data models
└── ui/              # TUI implementation
```

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Styling
- [Bubbles](https://github.com/charmbracelet/bubbles) - UI components

## License

MIT

