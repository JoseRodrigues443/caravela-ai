package integrations

import (
	"caravela-ai/src/integrations"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// getHeaderValue extracts a header value from message headers
func getHeaderValue(headers []Header, name string) string {
	for _, header := range headers {
		if strings.EqualFold(header.Name, name) {
			return header.Value
		}
	}
	return ""
}

// decodeBody decodes a base64 URL encoded body
func decodeBody(data string) string {
	// Replace URL-safe characters
	data = strings.ReplaceAll(data, "-", "+")
	data = strings.ReplaceAll(data, "_", "/")

	// Decode base64
	decoded, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return ""
	}

	return string(decoded)
}

// getMessageBody extracts the body from a Gmail message
func getMessageBody(msg GmailMessage) string {
	// Try to get plain text body first
	if msg.Payload.MimeType == "text/plain" && msg.Payload.Body.Data != "" {
		return decodeBody(msg.Payload.Body.Data)
	}

	// Check parts for text/plain
	for _, part := range msg.Payload.Parts {
		if part.MimeType == "text/plain" && part.Body.Data != "" {
			return decodeBody(part.Body.Data)
		}
	}

	// Fallback to snippet
	return msg.Snippet
}

// ToGenericUser converts a Gmail email address to a generic user
func (g *GmailIntegration) ToGenericUser(email string) *integrations.GenericUser {
	return &integrations.GenericUser{
		ID:       email,
		Username: email,
		Email:    email,
	}
}

// ToGenericMessage converts a Gmail message to a generic message
func (g *GmailIntegration) ToGenericMessage(msg GmailMessage) integrations.GenericMessage {
	from := getHeaderValue(msg.Payload.Headers, "From")
	subject := getHeaderValue(msg.Payload.Headers, "Subject")
	date := getHeaderValue(msg.Payload.Headers, "Date")

	// Parse internal date (milliseconds since epoch)
	var createdAt string
	if msg.InternalDate != "" {
		if timestamp, err := strconv.ParseInt(msg.InternalDate, 10, 64); err == nil {
			createdAt = time.Unix(timestamp/1000, 0).Format(time.RFC3339)
		}
	}
	if createdAt == "" {
		createdAt = time.Now().Format(time.RFC3339)
	}

	// Extract email address from "Name <email@domain.com>" format
	fromEmail := from
	if strings.Contains(from, "<") && strings.Contains(from, ">") {
		start := strings.Index(from, "<")
		end := strings.Index(from, ">")
		if start >= 0 && end > start {
			fromEmail = from[start+1 : end]
		}
	}

	// Determine channel based on labels
	channel := "inbox"
	for _, labelID := range msg.LabelIDs {
		if labelID == "IMPORTANT" {
			channel = "important"
			break
		} else if labelID == "STARRED" {
			channel = "starred"
			break
		}
	}

	// Get message body
	content := getMessageBody(msg)
	if content == "" {
		content = msg.Snippet
	}

	// Build attachments list
	var attachments []integrations.Attachment
	for _, part := range msg.Payload.Parts {
		if part.Filename != "" {
			attachments = append(attachments, integrations.Attachment{
				ID:       part.PartID,
				Type:     "file",
				Title:    part.Filename,
				MimeType: part.MimeType,
				Size:     int64(part.Body.Size),
			})
		}
	}

	return integrations.GenericMessage{
		ID:          msg.ID,
		Content:     fmt.Sprintf("Subject: %s\n\n%s", subject, content),
		Author:      g.ToGenericUser(fromEmail),
		CreatedAt:   createdAt,
		UpdatedAt:   createdAt,
		Channel:     channel,
		ThreadID:    msg.ThreadID,
		Source:      "gmail",
		Type:        "email",
		Attachments: attachments,
		Metadata: map[string]string{
			"from":    from,
			"subject": subject,
			"date":    date,
			"labels":  strings.Join(msg.LabelIDs, ","),
		},
	}
}

// ToGenericNotification converts a Gmail message to a generic notification
func (g *GmailIntegration) ToGenericNotification(msg GmailMessage) integrations.GenericNotification {
	from := getHeaderValue(msg.Payload.Headers, "From")
	subject := getHeaderValue(msg.Payload.Headers, "Subject")

	// Parse internal date
	var createdAt string
	if msg.InternalDate != "" {
		if timestamp, err := strconv.ParseInt(msg.InternalDate, 10, 64); err == nil {
			createdAt = time.Unix(timestamp/1000, 0).Format(time.RFC3339)
		}
	}
	if createdAt == "" {
		createdAt = time.Now().Format(time.RFC3339)
	}

	// Determine notification type based on labels
	notifType := "email"
	for _, labelID := range msg.LabelIDs {
		if labelID == "IMPORTANT" {
			notifType = "important_email"
			break
		} else if labelID == "CATEGORY_PROMOTIONS" {
			notifType = "promotion"
			break
		} else if labelID == "CATEGORY_SOCIAL" {
			notifType = "social"
			break
		}
	}

	// Check if read
	isRead := true
	for _, labelID := range msg.LabelIDs {
		if labelID == "UNREAD" {
			isRead = false
			break
		}
	}

	// Build Gmail URL
	gmailURL := fmt.Sprintf("https://mail.google.com/mail/u/0/#inbox/%s", msg.ID)

	return integrations.GenericNotification{
		ID:        msg.ID,
		Type:      notifType,
		Title:     subject,
		Content:   fmt.Sprintf("From: %s\n\n%s", from, msg.Snippet),
		CreatedAt: createdAt,
		URL:       gmailURL,
		IsRead:    isRead,
		Source:    "gmail",
		Metadata: map[string]string{
			"from":     from,
			"subject":  subject,
			"threadId": msg.ThreadID,
			"labels":   strings.Join(msg.LabelIDs, ","),
		},
	}
}

// ToGenericChannel converts a Gmail label to a generic channel
func (g *GmailIntegration) ToGenericChannel(label GmailLabel) integrations.GenericChannel {
	// Determine if the label represents a "private" channel
	isPrivate := label.Type == "user"

	// Use message counts as metadata
	description := fmt.Sprintf("%d messages (%d unread)", label.MessagesTotal, label.MessagesUnread)
	if label.Type == "system" {
		description = fmt.Sprintf("System label: %s", description)
	}

	return integrations.GenericChannel{
		ID:          label.ID,
		Name:        label.Name,
		Description: description,
		IsPrivate:   isPrivate,
		Source:      "gmail",
		CreatedAt:   time.Now().Format(time.RFC3339), // Gmail doesn't provide label creation time
		Metadata: map[string]string{
			"type":                  label.Type,
			"messagesTotal":         fmt.Sprintf("%d", label.MessagesTotal),
			"messagesUnread":        fmt.Sprintf("%d", label.MessagesUnread),
			"threadsTotal":          fmt.Sprintf("%d", label.ThreadsTotal),
			"threadsUnread":         fmt.Sprintf("%d", label.ThreadsUnread),
			"messageListVisibility": label.MessageListVisibility,
			"labelListVisibility":   label.LabelListVisibility,
		},
	}
}
