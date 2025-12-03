# Gmail Integration

This integration connects to Gmail using the Gmail API to track emails, notifications, and messages.

## Features

- **Email Tracking**: Monitor incoming emails and important messages
- **Notifications**: Get notified about unread emails and important messages
- **Labels as Channels**: Gmail labels are treated as channels for organization
- **Message Actions**: Send emails, reply, mark as read, add labels, and archive
- **Dry Run Mode**: Test without making actual API calls

## Configuration

### Prerequisites

1. **Google Cloud Project**: Create a project in [Google Cloud Console](https://console.cloud.google.com/)
2. **Enable Gmail API**: In your project, enable the Gmail API
3. **OAuth 2.0 Credentials**: Create OAuth 2.0 credentials
   - Application type: Web application or Desktop application
   - Add authorized redirect URIs
4. **OAuth Consent Screen**: Configure the consent screen
5. **Obtain Refresh Token**: Complete the OAuth flow to get a refresh token

### Required Configuration

The Gmail integration requires the following configuration parameters:

```json
{
  "client_id": "xxx.apps.googleusercontent.com",
  "client_secret": "GOCSPX-xxxxxxxxxxxxxxxxx",
  "refresh_token": "1//xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
  "email": "user@gmail.com"
}
```

#### Configuration Fields

- **client_id**: OAuth 2.0 Client ID from Google Cloud Console
- **client_secret**: OAuth 2.0 Client Secret from Google Cloud Console
- **refresh_token**: OAuth 2.0 Refresh Token obtained through OAuth flow
- **email**: Your Gmail email address

### Registration

Register the Gmail integration using the CLI:

```bash
caravela-ai register \
  --name "My Gmail" \
  --type gmail \
  --config '{"client_id":"xxx.apps.googleusercontent.com","client_secret":"GOCSPX-xxx","refresh_token":"1//xxx","email":"user@gmail.com"}' \
  --active
```

Or using a configuration file:

```bash
caravela-ai register \
  --name "My Gmail" \
  --type gmail \
  --config-file gmail-config.json \
  --active
```

## Settings

### Default Settings

- **Fetch Interval**: 15 minutes (Gmail changes frequently)
- **Enabled**: true
- **Include Spam**: false
- **Include Trash**: false
- **Max Results**: 50 messages per sync

### Customizable Settings

- **includeSpam** (boolean): Include messages from spam folder
- **includeTrash** (boolean): Include messages from trash folder
- **maxResults** (number, 1-500): Maximum number of messages to fetch per sync
- **labelFilter** (string): Comma-separated list of label IDs to filter (e.g., "INBOX,IMPORTANT,STARRED")

## API Methods

### Data Collection

- **GetUsers()**: Returns the authenticated user
- **GetNotifications()**: Fetches unread emails from inbox
- **GetMessages()**: Fetches all recent messages
- **GetChannels()**: Returns Gmail labels as channels

### Actions

The integration supports the following actions:

#### 1. Send Email
Send a new email message.

**Parameters:**
- `to` (required): Recipient email address
- `subject` (required): Email subject
- `body` (required): Email body content
- `cc` (optional): CC recipients (comma-separated)

#### 2. Reply to Email
Reply to an existing email.

**Parameters:**
- `message_id` (required): ID of the message to reply to
- `body` (required): Reply content

#### 3. Mark as Read
Mark an email as read.

**Parameters:**
- `message_id` (required): ID of the message to mark as read

#### 4. Add Label
Add a label to an email.

**Parameters:**
- `message_id` (required): ID of the message
- `label_id` (required): Label to add (e.g., "IMPORTANT", "STARRED")

#### 5. Archive Email
Archive an email (remove from inbox).

**Parameters:**
- `message_id` (required): ID of the message to archive

## Dry Run Mode

The integration supports dry run mode for testing:

```go
integration := NewGmailIntegration("test-gmail")
integration.SetDryRun(true)

// All methods will return fake data without making real API calls
messages, _ := integration.GetMessages(ctx)
```

## OAuth 2.0 Setup Guide

### Step 1: Create Google Cloud Project

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project or select an existing one
3. Note your Project ID

### Step 2: Enable Gmail API

1. In your project, go to "APIs & Services" > "Library"
2. Search for "Gmail API"
3. Click "Enable"

### Step 3: Create OAuth 2.0 Credentials

1. Go to "APIs & Services" > "Credentials"
2. Click "Create Credentials" > "OAuth client ID"
3. If prompted, configure the OAuth consent screen first
4. Choose application type:
   - **Desktop app**: For CLI/desktop applications
   - **Web application**: For web-based applications
5. Add authorized redirect URIs (e.g., `http://localhost:8080/callback`)
6. Click "Create"
7. Download the credentials JSON file

### Step 4: Configure OAuth Consent Screen

1. Go to "APIs & Services" > "OAuth consent screen"
2. Choose user type (External for testing, Internal for workspace)
3. Fill in required information:
   - App name
   - User support email
   - Developer contact email
4. Add scopes:
   - `https://www.googleapis.com/auth/gmail.readonly` (Read emails)
   - `https://www.googleapis.com/auth/gmail.send` (Send emails)
   - `https://www.googleapis.com/auth/gmail.modify` (Modify emails)
5. Add test users if using External user type

### Step 5: Obtain Refresh Token

You need to perform the OAuth flow once to get a refresh token. Here's a simple way:

1. Use Google's OAuth 2.0 Playground:
   - Go to [OAuth 2.0 Playground](https://developers.google.com/oauthplayground/)
   - Click the gear icon (⚙️) in the top right
   - Check "Use your own OAuth credentials"
   - Enter your Client ID and Client Secret
   - In the left panel, select "Gmail API v1"
   - Select the scopes you need
   - Click "Authorize APIs"
   - Sign in with your Google account
   - Click "Exchange authorization code for tokens"
   - Copy the "Refresh token"

2. Or use a tool like `gcloud`:
   ```bash
   gcloud auth application-default login --scopes=https://www.googleapis.com/auth/gmail.readonly,https://www.googleapis.com/auth/gmail.send,https://www.googleapis.com/auth/gmail.modify
   ```

### Required Scopes

- **Read emails**: `https://www.googleapis.com/auth/gmail.readonly`
- **Send emails**: `https://www.googleapis.com/auth/gmail.send`
- **Modify emails** (labels, mark read, etc.): `https://www.googleapis.com/auth/gmail.modify`
- **Full access**: `https://mail.google.com/` (not recommended unless necessary)

## Testing

Run the integration tests:

```bash
cd src/integrations/gmail
make test
```

Run with coverage:

```bash
go test -v -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Troubleshooting

### Common Issues

#### 1. "Invalid grant" error
- Your refresh token may have expired or been revoked
- Re-authorize the application and get a new refresh token

#### 2. "Insufficient permission" error
- Make sure you've added the required OAuth scopes
- Re-authorize with the correct scopes

#### 3. "API not enabled" error
- Enable the Gmail API in your Google Cloud project
- Wait a few minutes for the change to propagate

#### 4. Rate limiting
- Gmail API has rate limits
- Adjust the fetch interval in settings
- Consider implementing exponential backoff for retries

## Best Practices

1. **Security**:
   - Store credentials securely (they are encrypted in the database)
   - Never commit credentials to version control
   - Use environment variables for sensitive data during development
   - Regularly rotate your OAuth credentials

2. **Performance**:
   - Adjust `maxResults` based on your needs
   - Use label filters to reduce the number of messages fetched
   - Consider implementing pagination for large mailboxes

3. **Rate Limits**:
   - Be aware of Gmail API quotas
   - Default fetch interval of 15 minutes is usually sufficient
   - Implement exponential backoff for API errors

4. **Privacy**:
   - Only request the minimum required scopes
   - Be transparent about what data you're accessing
   - Follow Google's API Terms of Service

## Resources

- [Gmail API Documentation](https://developers.google.com/gmail/api)
- [OAuth 2.0 for Web Applications](https://developers.google.com/identity/protocols/oauth2/web-server)
- [Gmail API Scopes](https://developers.google.com/gmail/api/auth/scopes)
- [Gmail API Quotas and Limits](https://developers.google.com/gmail/api/reference/quota)
- [OAuth 2.0 Playground](https://developers.google.com/oauthplayground/)

## License

This integration is part of the Caravela AI project.


