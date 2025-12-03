# Gmail Integration - Quick Start Guide

## 🚀 Quick Setup (5 Minutes)

### Step 1: Get Google OAuth Credentials

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project (or select existing)
3. Enable **Gmail API**:
   - Navigate to "APIs & Services" > "Library"
   - Search for "Gmail API"
   - Click "Enable"

4. Create OAuth 2.0 Credentials:
   - Go to "APIs & Services" > "Credentials"
   - Click "Create Credentials" > "OAuth client ID"
   - Choose "Desktop app" or "Web application"
   - Download the credentials JSON

### Step 2: Get Refresh Token

Use [Google OAuth 2.0 Playground](https://developers.google.com/oauthplayground/):

1. Click the ⚙️ (Settings) icon
2. Check "Use your own OAuth credentials"
3. Enter your **Client ID** and **Client Secret**
4. In the left panel, select "Gmail API v1"
5. Select these scopes:
   - `https://www.googleapis.com/auth/gmail.readonly`
   - `https://www.googleapis.com/auth/gmail.send`
   - `https://www.googleapis.com/auth/gmail.modify`
6. Click "Authorize APIs"
7. Sign in with your Google account
8. Click "Exchange authorization code for tokens"
9. Copy the **Refresh token**

### Step 3: Register the Integration

Create a config file `gmail-config.json`:

```json
{
  "client_id": "YOUR_CLIENT_ID.apps.googleusercontent.com",
  "client_secret": "GOCSPX-YOUR_CLIENT_SECRET",
  "refresh_token": "1//YOUR_REFRESH_TOKEN",
  "email": "your-email@gmail.com"
}
```

Register using the CLI:

```bash
caravela-ai register \
  --name "My Gmail" \
  --type gmail \
  --config-file gmail-config.json \
  --active
```

### Step 4: Verify

Check that the integration is registered:

```bash
caravela-ai serve
```

Then visit `http://localhost:8080` and check the Integrations page.

## ✅ That's It!

Your Gmail integration is now active and will:
- ✉️ Fetch unread emails as notifications (every 15 minutes)
- 📨 Track all recent messages
- 🏷️ Organize by Gmail labels (as channels)
- 🤖 Enable AI-powered email actions

## 🎯 Quick Actions

### Send an Email (via UI)
1. Go to Integrations > Gmail
2. Click "Actions"
3. Select "Send Email"
4. Fill in recipient, subject, and body
5. Click "Send"

### Mark Emails as Read
1. View notifications
2. Select Gmail notifications
3. Click "Mark as Read"

### Archive Emails
1. View messages
2. Select email
3. Click "Archive"

## ⚙️ Customize Settings

Adjust these settings in the UI (Integrations > Gmail > Settings):

- **Fetch Interval**: How often to check for new emails (5m - 2h)
- **Max Results**: Number of messages to fetch per sync (1-500)
- **Label Filter**: Only fetch from specific labels (e.g., "INBOX,IMPORTANT")
- **Include Spam**: Whether to include spam folder
- **Include Trash**: Whether to include trash folder

## 🔐 Security Notes

- ✅ Credentials are encrypted in the database
- ✅ Access tokens auto-refresh (you don't need to update them)
- ✅ Only minimum required scopes are used
- ⚠️ Never share your `client_secret` or `refresh_token`
- ⚠️ Revoke access in [Google Account Settings](https://myaccount.google.com/permissions) if compromised

## 🐛 Troubleshooting

### "Invalid grant" error
**Solution**: Your refresh token expired. Get a new one from OAuth Playground.

### "Insufficient permission" error
**Solution**: Make sure you authorized all required scopes (readonly, send, modify).

### "API not enabled" error
**Solution**: Enable the Gmail API in Google Cloud Console and wait a few minutes.

### No emails showing up
**Solution**: 
1. Check the fetch interval in settings
2. Verify the label filter (if set)
3. Check logs for authentication errors
4. Ensure the integration is marked as "Active"

## 📚 Full Documentation

For detailed information, see:
- [Gmail Integration README](README.md) - Complete guide
- [GMAIL_INTEGRATION_SUMMARY.md](../../GMAIL_INTEGRATION_SUMMARY.md) - Technical details

## 🎉 Next Steps

1. ✅ Configure AI workflows to process emails automatically
2. ✅ Set up custom label filters for important emails
3. ✅ Integrate with other services (Slack, Jira, etc.)
4. ✅ Create automated email responses with AI

---

**Need Help?** Check the [full documentation](README.md) or create an issue.

