package graph

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"teams-tui/auth"
	"teams-tui/models"
)

const graphAPIBaseURL = "https://graph.microsoft.com/v1.0"

// Client is a Microsoft Graph API client
type Client struct {
	httpClient  *http.Client
	authenticator *auth.Authenticator
}

// NewClient creates a new Graph API client
func NewClient(authenticator *auth.Authenticator) *Client {
	return &Client{
		httpClient:    &http.Client{Timeout: 30 * time.Second},
		authenticator: authenticator,
	}
}

// makeRequest makes an authenticated request to the Graph API
func (c *Client) makeRequest(ctx context.Context, method, endpoint string, body interface{}) (*http.Response, error) {
	token, err := c.authenticator.GetToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	url := graphAPIBaseURL + endpoint
	
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("API request failed: %s - %s", resp.Status, string(respBody))
	}

	return resp, nil
}

// GetChats retrieves all chats for the authenticated user
func (c *Client) GetChats(ctx context.Context) ([]models.Chat, error) {
	var allChats []models.Chat
	endpoint := "/me/chats?$top=50&$expand=members"

	for {
		resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
		if err != nil {
			return nil, err
		}

		var chatResponse models.ChatResponse
		if err := json.NewDecoder(resp.Body).Decode(&chatResponse); err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("failed to decode chats response: %w", err)
		}
		resp.Body.Close()

		allChats = append(allChats, chatResponse.Value...)

		if chatResponse.NextLink == "" {
			break
		}
		// Extract endpoint from nextLink
		endpoint = chatResponse.NextLink[len(graphAPIBaseURL):]
	}

	return allChats, nil
}

// GetChatMessages retrieves messages from a specific chat
func (c *Client) GetChatMessages(ctx context.Context, chatID string, limit int) ([]models.Message, error) {
	if limit <= 0 {
		limit = 50
	}
	endpoint := fmt.Sprintf("/me/chats/%s/messages?$top=%d&$orderby=lastModifiedDateTime desc", chatID, limit)

	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var messageResponse models.MessageResponse
	if err := json.NewDecoder(resp.Body).Decode(&messageResponse); err != nil {
		return nil, fmt.Errorf("failed to decode messages response: %w", err)
	}

	// Reverse to show oldest first
	for i, j := 0, len(messageResponse.Value)-1; i < j; i, j = i+1, j-1 {
		messageResponse.Value[i], messageResponse.Value[j] = messageResponse.Value[j], messageResponse.Value[i]
	}

	return messageResponse.Value, nil
}

// SendChatMessage sends a message to a chat
func (c *Client) SendChatMessage(ctx context.Context, chatID, content string) (*models.Message, error) {
	endpoint := fmt.Sprintf("/me/chats/%s/messages", chatID)

	reqBody := models.SendMessageRequest{
		Body: models.MessageBody{
			ContentType: "text",
			Content:     content,
		},
	}

	resp, err := c.makeRequest(ctx, "POST", endpoint, reqBody)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var message models.Message
	if err := json.NewDecoder(resp.Body).Decode(&message); err != nil {
		return nil, fmt.Errorf("failed to decode message response: %w", err)
	}

	return &message, nil
}

// GetTeams retrieves all teams the user is a member of
func (c *Client) GetTeams(ctx context.Context) ([]models.Team, error) {
	endpoint := "/me/joinedTeams"

	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var teamResponse models.TeamResponse
	if err := json.NewDecoder(resp.Body).Decode(&teamResponse); err != nil {
		return nil, fmt.Errorf("failed to decode teams response: %w", err)
	}

	return teamResponse.Value, nil
}

// GetChannels retrieves channels for a team
func (c *Client) GetChannels(ctx context.Context, teamID string) ([]models.Channel, error) {
	endpoint := fmt.Sprintf("/teams/%s/channels", teamID)

	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var channelResponse models.ChannelResponse
	if err := json.NewDecoder(resp.Body).Decode(&channelResponse); err != nil {
		return nil, fmt.Errorf("failed to decode channels response: %w", err)
	}

	return channelResponse.Value, nil
}

// GetChannelMessages retrieves messages from a channel
func (c *Client) GetChannelMessages(ctx context.Context, teamID, channelID string, limit int) ([]models.Message, error) {
	if limit <= 0 {
		limit = 50
	}
	endpoint := fmt.Sprintf("/teams/%s/channels/%s/messages?$top=%d&$orderby=lastModifiedDateTime desc", teamID, channelID, limit)

	resp, err := c.makeRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var messageResponse models.MessageResponse
	if err := json.NewDecoder(resp.Body).Decode(&messageResponse); err != nil {
		return nil, fmt.Errorf("failed to decode messages response: %w", err)
	}

	// Reverse to show oldest first
	for i, j := 0, len(messageResponse.Value)-1; i < j; i, j = i+1, j-1 {
		messageResponse.Value[i], messageResponse.Value[j] = messageResponse.Value[j], messageResponse.Value[i]
	}

	return messageResponse.Value, nil
}

// SendChannelMessage sends a message to a channel
func (c *Client) SendChannelMessage(ctx context.Context, teamID, channelID, content string) (*models.Message, error) {
	endpoint := fmt.Sprintf("/teams/%s/channels/%s/messages", teamID, channelID)

	reqBody := models.SendMessageRequest{
		Body: models.MessageBody{
			ContentType: "text",
			Content:     content,
		},
	}

	resp, err := c.makeRequest(ctx, "POST", endpoint, reqBody)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var message models.Message
	if err := json.NewDecoder(resp.Body).Decode(&message); err != nil {
		return nil, fmt.Errorf("failed to decode message response: %w", err)
	}

	return &message, nil
}

