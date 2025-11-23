package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"teams-tui/graph"
	"teams-tui/models"
)

const (
	sidebarWidth = 30
	pollInterval = 5 * time.Second
)

var (
	titleStyle        = lipgloss.NewStyle().MarginLeft(2)
	itemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	selectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	messageStyle      = lipgloss.NewStyle().Padding(0, 1)
	senderStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("5")).Bold(true)
	timestampStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Faint(true)
	errorStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true)
	inputStyle        = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("238")).Padding(0, 1)
)

// ChatItem represents an item in the chat list
type ChatItem struct {
	Chat models.Chat
}

func (i ChatItem) FilterValue() string {
	if i.Chat.Topic != "" {
		return i.Chat.Topic
	}
	// For 1-on-1 chats, use member names
	if len(i.Chat.Members) > 0 {
		var names []string
		for _, m := range i.Chat.Members {
			if m.DisplayName != "" {
				names = append(names, m.DisplayName)
			}
		}
		return strings.Join(names, ", ")
	}
	return i.Chat.ID
}

func (i ChatItem) Title() string {
	return i.FilterValue()
}

func (i ChatItem) Description() string {
	return i.Chat.ChatType
}

// Model represents the application state
type Model struct {
	client *graph.Client
	ctx    context.Context
	cancel context.CancelFunc

	chatList     list.Model
	chats        []models.Chat
	messages     []models.Message
	viewport     viewport.Model
	input        textinput.Model
	width        int
	height       int
	selectedChat *models.Chat
	loading      bool
	error        string
	lastPoll     time.Time
}

// NewModel creates a new model
func NewModel(client *graph.Client) *Model {
	ctx, cancel := context.WithCancel(context.Background())

	// Initialize chat list
	items := []list.Item{}
	chatList := list.New(items, list.NewDefaultDelegate(), 0, 0)
	chatList.Title = "Chats"
	chatList.SetShowStatusBar(false)
	chatList.SetFilteringEnabled(true)
	chatList.Styles.Title = titleStyle
	chatList.Styles.PaginationStyle = lipgloss.NewStyle()
	chatList.Styles.HelpStyle = lipgloss.NewStyle()

	// Initialize viewport
	vp := viewport.New(0, 0)
	vp.Style = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("238"))

	// Initialize input
	ti := textinput.New()
	ti.Placeholder = "Type a message..."
	ti.Focus()
	ti.CharLimit = 4000
	ti.Width = 50

	return &Model{
		client:   client,
		ctx:      ctx,
		cancel:   cancel,
		chatList: chatList,
		viewport: vp,
		input:    ti,
		loading:  true,
	}
}

// Init initializes the model
func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		m.loadChats(),
		textinput.Blink,
	)
}

// Update handles messages and updates the model
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.chatList.SetWidth(sidebarWidth)
		m.chatList.SetHeight(msg.Height - 2)
		m.viewport.Width = msg.Width - sidebarWidth - 4
		m.viewport.Height = msg.Height - 4
		m.input.Width = msg.Width - sidebarWidth - 6
		m.updateViewport()
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.cancel()
			return m, tea.Quit
		case "enter":
			if m.input.Focused() {
				return m, m.sendMessage()
			}
		case "esc":
			if m.input.Focused() {
				m.input.Blur()
			} else {
				m.input.Focus()
			}
		}

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case chatsLoadedMsg:
		m.chats = msg.chats
		m.loading = false
		items := make([]list.Item, len(msg.chats))
		for i, chat := range msg.chats {
			items[i] = ChatItem{Chat: chat}
		}
		m.chatList.SetItems(items)
		cmds = append(cmds, m.schedulePoll())

	case messagesLoadedMsg:
		m.messages = msg.messages
		m.updateViewport()
		m.lastPoll = time.Now()
		cmds = append(cmds, m.schedulePoll())

	case messageSentMsg:
		if msg.err != nil {
			m.error = fmt.Sprintf("Failed to send message: %v", msg.err)
		} else {
			m.input.SetValue("")
			cmds = append(cmds, m.loadMessages())
		}

	case pollMsg:
		if m.selectedChat != nil {
			cmds = append(cmds, m.loadMessages())
		}
		cmds = append(cmds, m.schedulePoll())

	case errorMsg:
		m.error = msg.err.Error()
		m.loading = false
	}

	// Update sub-components
	var cmd tea.Cmd

	if m.input.Focused() {
		m.input, cmd = m.input.Update(msg)
		cmds = append(cmds, cmd)
	} else {
		m.chatList, cmd = m.chatList.Update(msg)
		cmds = append(cmds, cmd)

		// Check if selection changed
		if selectedItem := m.chatList.SelectedItem(); selectedItem != nil {
			chatItem := selectedItem.(ChatItem)
			if m.selectedChat == nil || m.selectedChat.ID != chatItem.Chat.ID {
				// Store a copy of the Chat to avoid dangling pointer
				chatCopy := chatItem.Chat
				m.selectedChat = &chatCopy
				m.messages = nil
				m.updateViewport()
				cmds = append(cmds, m.loadMessages())
			}
		}
	}

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

// View renders the UI
func (m *Model) View() string {
	if m.loading && len(m.chats) == 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, "Loading chats...")
	}

	if len(m.chats) == 0 && !m.loading {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, "No chats found")
	}

	// Error message
	errorView := ""
	if m.error != "" {
		errorView = errorStyle.Render("Error: "+m.error) + "\n"
	}

	// Sidebar
	sidebar := m.chatList.View()

	// Main area
	mainArea := m.viewport.View()
	if m.selectedChat == nil {
		helpText := "Select a chat from the sidebar to view messages\n\n" +
			"Keyboard shortcuts:\n" +
			"  Enter - Send message\n" +
			"  Esc - Toggle focus\n" +
			"  q or Ctrl+C - Quit\n" +
			"  Mouse click - Select chat"
		mainArea = lipgloss.Place(m.viewport.Width, m.viewport.Height, lipgloss.Center, lipgloss.Center, helpText)
	}

	// Input area
	inputArea := inputStyle.Render(m.input.View())
	inputWidth := m.width - sidebarWidth - 4
	if inputWidth < 0 {
		inputWidth = 0
	}
	inputArea = lipgloss.PlaceHorizontal(inputWidth, lipgloss.Left, inputArea)

	// Layout
	topHeight := m.height - 3
	if m.error != "" {
		topHeight--
	}
	if topHeight < 0 {
		topHeight = 0
	}

	top := lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(sidebarWidth).Render(sidebar),
		lipgloss.NewStyle().Width(m.width-sidebarWidth).Render(mainArea))

	layout := top
	if m.error != "" {
		layout = lipgloss.JoinVertical(lipgloss.Left, errorView, top)
	}
	layout = lipgloss.JoinVertical(lipgloss.Left, layout, inputArea)

	return layout
}

// handleMouse handles mouse events
func (m *Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg.Type {
	case tea.MouseWheelUp:
		if !m.input.Focused() {
			m.viewport.LineUp(3)
		}
	case tea.MouseWheelDown:
		if !m.input.Focused() {
			m.viewport.LineDown(3)
		}
	case tea.MouseLeft:
		// Handle clicks in chat list
		if msg.X < sidebarWidth {
			// Delegate to list for selection
			var cmd tea.Cmd
			m.chatList, cmd = m.chatList.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}

// updateViewport updates the viewport content
func (m *Model) updateViewport() {
	if len(m.messages) == 0 {
		m.viewport.SetContent("No messages")
		return
	}

	var content strings.Builder
	for _, msg := range m.messages {
		sender := msg.From.User.DisplayName
		if sender == "" {
			sender = "Unknown"
		}

		timestamp := msg.CreatedDateTime.Format("15:04")

		content.WriteString(senderStyle.Render(sender))
		content.WriteString(" ")
		content.WriteString(timestampStyle.Render(timestamp))
		content.WriteString("\n")

		// Clean HTML tags if present
		text := msg.Body.Content
		if msg.Body.ContentType == "html" {
			text = cleanHTML(text)
		}

		content.WriteString(messageStyle.Render(text))
		content.WriteString("\n\n")
	}

	m.viewport.SetContent(content.String())
	m.viewport.GotoBottom()
}

// cleanHTML removes basic HTML tags (simple implementation)
func cleanHTML(html string) string {
	// Very basic HTML tag removal
	text := html
	text = strings.ReplaceAll(text, "<br>", "\n")
	text = strings.ReplaceAll(text, "<br/>", "\n")
	text = strings.ReplaceAll(text, "<br />", "\n")
	// Remove other tags (very basic)
	for {
		start := strings.Index(text, "<")
		if start == -1 {
			break
		}
		end := strings.Index(text[start:], ">")
		if end == -1 {
			break
		}
		text = text[:start] + text[start+end+1:]
	}
	return strings.TrimSpace(text)
}

// Message types
type chatsLoadedMsg struct {
	chats []models.Chat
}

type messagesLoadedMsg struct {
	messages []models.Message
}

type messageSentMsg struct {
	err error
}

type pollMsg struct{}

type errorMsg struct {
	err error
}

// Commands
func (m *Model) loadChats() tea.Cmd {
	return func() tea.Msg {
		chats, err := m.client.GetChats(m.ctx)
		if err != nil {
			return errorMsg{err: err}
		}
		return chatsLoadedMsg{chats: chats}
	}
}

func (m *Model) loadMessages() tea.Cmd {
	if m.selectedChat == nil {
		return nil
	}

	return func() tea.Msg {
		messages, err := m.client.GetChatMessages(m.ctx, m.selectedChat.ID, 50)
		if err != nil {
			return errorMsg{err: err}
		}
		return messagesLoadedMsg{messages: messages}
	}
}

func (m *Model) sendMessage() tea.Cmd {
	if m.selectedChat == nil || m.input.Value() == "" {
		return nil
	}

	content := m.input.Value()
	chatID := m.selectedChat.ID

	return func() tea.Msg {
		_, err := m.client.SendChatMessage(m.ctx, chatID, content)
		return messageSentMsg{err: err}
	}
}

func (m *Model) schedulePoll() tea.Cmd {
	return tea.Tick(pollInterval, func(time.Time) tea.Msg {
		return pollMsg{}
	})
}
