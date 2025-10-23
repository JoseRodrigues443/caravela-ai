# AI Settings UI Test Guide

This guide explains how to test the AI settings functionality in the Caravela AI UI.

## Prerequisites

1. **Backend Server Running**: Make sure the Caravela AI backend is running on `http://localhost:8765`
2. **UI Built**: The UI should be built and running (either in development or production mode)

## Testing Steps

### 1. Access AI Settings

1. Open the Caravela AI application
2. Click on the **Settings** tab in the main navigation
3. Click on the **AI Settings** sub-tab

### 2. Test AI Enable/Disable Toggle

1. **Initial State**: The AI toggle should be ON by default (green/blue)
2. **Toggle Off**: Click the toggle to disable AI features
   - The toggle should turn gray/off
   - The info message should update to show "AI features are disabled"
3. **Toggle On**: Click the toggle again to re-enable AI features
   - The toggle should turn green/blue
   - The info message should update to show "AI features are enabled"

### 3. Test Integration Blacklist

#### Add Integration to Blacklist
1. Click **"Add Integration to Blacklist"** button
2. Select an integration from the dropdown (e.g., "Github", "Slack", "Jira")
3. Click **"Add"**
4. The integration should appear in the blacklist with a red background
5. The integration should be removed from the dropdown options

#### Remove Integration from Blacklist
1. Find an integration in the blacklist
2. Click the trash icon next to it
3. The integration should be removed from the blacklist
4. The integration should reappear in the dropdown options

#### Clear All Blacklist
1. If there are items in the blacklist, click **"Clear All"**
2. All integrations should be removed from the blacklist
3. All integrations should be available in the dropdown

### 4. Test Error Handling

1. **Network Error**: Stop the backend server and try to toggle AI settings
   - Should show an error message
   - Settings should not change
2. **Invalid Data**: Try to add the same integration twice
   - Should handle gracefully without errors

### 5. Test Persistence

1. Make changes to AI settings
2. Refresh the page or restart the application
3. Settings should persist and be loaded correctly

## Expected Behavior

### Visual Indicators
- **Loading State**: Spinner when loading settings
- **Saving State**: "Saving..." indicator when updating settings
- **Error State**: Red error messages for failed operations
- **Success State**: Smooth transitions and updated UI

### Data Flow
- Settings are loaded from the backend API on component mount
- Changes are immediately sent to the backend API
- UI updates optimistically for better user experience
- Error states revert changes if API calls fail

## API Endpoints Used

- `GET /api/ai/settings` - Load current AI settings
- `PUT /api/ai/settings` - Update AI settings

## Troubleshooting

### Common Issues

1. **Settings not loading**
   - Check if backend server is running
   - Check browser console for API errors
   - Verify API endpoint is accessible

2. **Changes not saving**
   - Check network connectivity
   - Verify backend API is responding
   - Check browser console for error messages

3. **UI not updating**
   - Check if React state is updating correctly
   - Verify API responses are being processed
   - Check for JavaScript errors in console

### Debug Information

- Open browser developer tools (F12)
- Check the Network tab for API calls
- Check the Console tab for error messages
- Verify API responses contain expected data structure

## Test Data

### Default Settings
```json
{
  "id": 1,
  "allow_ai": true,
  "blacklist": [],
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### Available Integration Types
- github
- gitlab
- slack
- jira
- zapier

## Success Criteria

✅ AI toggle works correctly (on/off states)
✅ Integration blacklist can be managed (add/remove/clear)
✅ Settings persist across page refreshes
✅ Error handling works for network issues
✅ Loading and saving states are shown
✅ UI is responsive and intuitive
✅ All API calls work correctly

