# AI Integration System

This document describes the AI integration system implemented in Caravela AI, which provides intelligent action suggestions for various types of events.

## Overview

The AI system is designed to analyze events from different sources (GitHub, Slack, Calendar, Email) and provide contextual action suggestions. It supports multiple AI providers with a focus on local processing for privacy and speed.

## Architecture

### Core Components

1. **AI Provider Abstraction Layer** (`src/ai/types.go`)
   - Defines interfaces for AI providers
   - Supports Ollama (local), Cloud (mocked), and Enterprise providers
   - Handles completion requests, streaming, and model management

2. **Ollama Provider** (`src/ai/providers/ollama.go`)
   - Implements OpenAI-compatible API for Ollama
   - Supports model downloading and management
   - Optimized for local processing

3. **Cloud Provider** (`src/ai/providers/cloud.go`)
   - Currently mocked and delegates to local provider
   - Ready for future cloud API integration
   - Includes token tracking simulation

4. **AI Router** (`src/ai/router.go`)
   - Manages provider selection based on configuration
   - Handles failover and health checking
   - Supports auto mode for intelligent provider selection

5. **Event Processor** (`src/ai/services/event_processor.go`)
   - Analyzes events and generates action suggestions
   - Supports batch processing
   - Validates and ranks suggestions

6. **Prompt Builder** (`src/ai/services/prompt_builder.go`)
   - Creates context-aware prompts for different event types
   - Optimized for structured JSON output
   - Handles various event metadata

### API Endpoints

The system exposes REST API endpoints for AI functionality:

- `POST /api/v1/ai/suggest-actions` - Get action suggestions for an event
- `POST /api/v1/ai/suggest-actions/batch` - Process multiple events
- `POST /api/v1/ai/complete` - General AI completion
- `GET /api/v1/ai/models` - List available models
- `POST /api/v1/ai/models/pull` - Download a model
- `GET /api/v1/ai/health` - Check provider health
- `GET /api/v1/ai/settings` - Get AI configuration
- `PUT /api/v1/ai/settings` - Update AI configuration

### Frontend Components

1. **ActionSuggestionCard** - Displays AI suggestions for events
2. **EnhancedAISettings** - Comprehensive AI configuration UI
3. **ModelManagement** - Download and manage AI models
4. **AIDemo** - Interactive demo of AI capabilities

## Supported Event Types

### Merge Requests
- **Actions**: review, approve, request_changes, comment, dismiss
- **Context**: Author, changed files, comments, reviewers, urgency
- **Use Case**: GitHub/GitLab pull request notifications

### Slack Messages
- **Actions**: reply, react, archive, escalate, ignore
- **Context**: Sender, channel, mentions, urgency, message type
- **Use Case**: Slack notifications and mentions

### Calendar Events
- **Actions**: accept, decline, reschedule, prepare, delegate
- **Context**: Attendees, location, conflicts, priority
- **Use Case**: Meeting invitations and calendar events

### Emails
- **Actions**: reply, archive, flag, schedule, forward, delete
- **Context**: Sender, recipients, attachments, urgency
- **Use Case**: Email notifications and work messages

## Recommended Models

### Primary: Llama 3.2 3B Instruct
- **Model**: `llama3.2:3b`
- **Size**: ~2GB (quantized)
- **Speed**: ~50-100 tokens/sec on modern CPU
- **Quality**: Excellent for task classification and action suggestion
- **Context**: 128K tokens

### Alternative: Phi-3.5 Mini
- **Model**: `phi3.5:3.8b`
- **Size**: ~2.2GB
- **Speed**: Similar to Llama 3.2
- **Quality**: Very good for structured outputs

### Fallback: Gemma 2 2B
- **Model**: `gemma2:2b`
- **Size**: ~1.6GB
- **Speed**: Fastest option
- **Quality**: Good enough for simple classifications

## Setup Instructions

### 1. Install Ollama

```bash
# macOS
brew install ollama

# Linux
curl -fsSL https://ollama.ai/install.sh | sh

# Windows
# Download from https://ollama.ai/download
```

### 2. Start Ollama Service

```bash
ollama serve
```

### 3. Download Recommended Model

```bash
ollama pull llama3.2:3b
```

### 4. Verify Installation

```bash
# Test the model
ollama run llama3.2:3b "Hello, how are you?"

# Check API
curl http://localhost:11434/v1/models
```

### 5. Start Caravela AI

```bash
# Start the backend
make serve

# Start the frontend (in another terminal)
cd src/ui && npm run tauri dev
```

## Configuration

### AI Settings

The AI system can be configured through the settings UI or API:

```json
{
  "mode": "local",           // local, cloud, auto, enterprise
  "privacy_mode": true,      // Keep processing local
  "local_model": "llama3.2:3b"  // Default model for local processing
}
```

### Provider Modes

- **Local**: Use Ollama for all processing (recommended)
- **Cloud**: Use cloud providers (currently mocked)
- **Auto**: Automatically choose best available provider
- **Enterprise**: Use enterprise AI services (future)

## Usage Examples

### Getting Action Suggestions

```typescript
import { useActionSuggestions } from './hooks/useAI';

const { suggestActions } = useActionSuggestions();

const event = {
  event_type: 'merge_request',
  source: 'github',
  title: 'Add user authentication',
  description: 'Implement OAuth2 authentication...',
  metadata: {
    author: 'john.doe',
    changed_files: 12,
    urgency: 'medium'
  }
};

const suggestions = await suggestActions(event);
```

### Managing Models

```typescript
import { useAIModels } from './hooks/useAI';

const { models, pullModel } = useAIModels();

// Download a model
await pullModel('llama3.2:3b');

// List available models
console.log(models);
```

### AI Configuration

```typescript
import { useAIConfig } from './hooks/useAI';

const { config, updateConfig } = useAIConfig();

// Update configuration
await updateConfig({
  mode: 'local',
  privacy_mode: true,
  local_model: 'llama3.2:3b'
});
```

## Performance Targets

- **Action suggestion latency**: < 2 seconds (p95)
- **Model load time**: < 1 second (warm)
- **Memory usage**: < 4GB (with model loaded)
- **Concurrent requests**: Support 5+ simultaneous

## Troubleshooting

### Common Issues

1. **Ollama not running**
   ```bash
   # Check if Ollama is running
   curl http://localhost:11434/v1/models
   
   # Start Ollama if not running
   ollama serve
   ```

2. **Model not found**
   ```bash
   # List available models
   ollama list
   
   # Pull the recommended model
   ollama pull llama3.2:3b
   ```

3. **Slow responses**
   - Ensure you're using a quantized model (q4_K_M)
   - Check system resources (CPU, RAM)
   - Consider using a smaller model for faster responses

4. **API connection issues**
   - Verify backend is running on port 8765
   - Check CORS settings for Tauri frontend
   - Ensure firewall allows local connections

### Debug Mode

Enable debug logging by setting the log level:

```bash
# Backend
export LOG_LEVEL=debug
make serve

# Frontend
npm run tauri dev -- --debug
```

## Future Enhancements

### Phase 2 Features
- [ ] Real cloud provider integration
- [ ] Advanced prompt templates
- [ ] Caching for repeated events
- [ ] Settings persistence
- [ ] Better error handling

### Phase 3 Features
- [ ] Enterprise provider support
- [ ] Token management and billing
- [ ] Advanced UI with history
- [ ] Custom model fine-tuning
- [ ] Multi-language support

## Contributing

When contributing to the AI system:

1. Follow the existing code structure
2. Add tests for new functionality
3. Update documentation
4. Ensure backward compatibility
5. Test with different models and providers

## License

This AI integration system is part of Caravela AI and follows the same license terms.
