package models

import "time"

// Chat represents a Teams chat (1-on-1 or group)
type Chat struct {
	ID                string    `json:"id"`
	Topic             string    `json:"topic"`
	CreatedDateTime   time.Time `json:"createdDateTime"`
	LastUpdatedDateTime time.Time `json:"lastUpdatedDateTime"`
	ChatType          string    `json:"chatType"` // "oneOnOne", "group", "meeting"
	WebURL            string    `json:"webUrl"`
	Members           []ChatMember `json:"members"`
}

// ChatMember represents a member in a chat
type ChatMember struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Roles       []string `json:"roles"`
}

// Message represents a Teams message
type Message struct {
	ID                string    `json:"id"`
	CreatedDateTime   time.Time `json:"createdDateTime"`
	LastModifiedDateTime time.Time `json:"lastModifiedDateTime"`
	MessageType       string    `json:"messageType"` // "message", "systemEventMessage"
	Body              MessageBody `json:"body"`
	From              MessageSender `json:"from"`
	Subject           string    `json:"subject,omitempty"`
	Importance        string    `json:"importance"`
	Reactions         []Reaction `json:"reactions,omitempty"`
}

// MessageBody represents the body of a message
type MessageBody struct {
	ContentType string `json:"contentType"` // "text", "html"
	Content     string `json:"content"`
}

// MessageSender represents the sender of a message
type MessageSender struct {
	User User `json:"user"`
}

// User represents a Teams user
type User struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	UserIdentityType string `json:"userIdentityType"`
}

// Reaction represents a message reaction
type Reaction struct {
	ReactionType string `json:"reactionType"`
	CreatedDateTime time.Time `json:"createdDateTime"`
	User User `json:"user"`
}

// Team represents a Microsoft Teams team
type Team struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Description string `json:"description"`
	InternalID  string `json:"internalId"`
}

// Channel represents a Teams channel
type Channel struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Description string `json:"description"`
	Email       string `json:"email"`
	WebURL      string `json:"webUrl"`
	MembershipType string `json:"membershipType"`
}

// ChatResponse represents the API response for listing chats
type ChatResponse struct {
	Value []Chat `json:"value"`
	NextLink string `json:"@odata.nextLink,omitempty"`
}

// MessageResponse represents the API response for listing messages
type MessageResponse struct {
	Value []Message `json:"value"`
	NextLink string `json:"@odata.nextLink,omitempty"`
}

// TeamResponse represents the API response for listing teams
type TeamResponse struct {
	Value []Team `json:"value"`
	NextLink string `json:"@odata.nextLink,omitempty"`
}

// ChannelResponse represents the API response for listing channels
type ChannelResponse struct {
	Value []Channel `json:"value"`
	NextLink string `json:"@odata.nextLink,omitempty"`
}

// SendMessageRequest represents the request body for sending a message
type SendMessageRequest struct {
	Body MessageBody `json:"body"`
}

