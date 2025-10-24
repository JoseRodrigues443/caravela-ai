import React, { useState } from 'react';
import { ActionSuggestionCard } from './ActionSuggestionCard';
import { Event, ActionSuggestion } from '../hooks/useAI';
import { icons } from '../icons';

export const AIDemo: React.FC = () => {
  const [selectedEvent, setSelectedEvent] = useState<string>('merge_request');
  const [selectedSuggestion, setSelectedSuggestion] = useState<ActionSuggestion | null>(null);

  // Sample events for demonstration
  const sampleEvents: Record<string, Event> = {
    merge_request: {
      event_type: 'merge_request',
      source: 'github',
      title: 'Add user authentication system',
      description: 'Implement OAuth2 authentication with Google and GitHub providers. Includes user registration, login, and session management.',
      metadata: {
        author: 'john.doe',
        changed_files: 12,
        comments: 3,
        reviewers: ['jane.smith', 'bob.wilson'],
        is_draft: false,
        urgency: 'medium',
      },
      received_at: new Date().toISOString(),
    },
    slack_message: {
      event_type: 'slack_message',
      source: 'slack',
      title: 'Slack Message',
      description: '@miguel Can you review the PR #1234? It\'s blocking the release and we need your approval.',
      metadata: {
        sender: 'sarah.johnson',
        channel: '#engineering',
        is_thread: false,
        mentions_me: true,
        is_urgent: true,
        message_type: 'mention',
      },
      received_at: new Date().toISOString(),
    },
    calendar: {
      event_type: 'calendar',
      source: 'google_calendar',
      title: 'Sprint Planning Meeting',
      description: 'Weekly sprint planning meeting to discuss upcoming features and assign tasks.',
      metadata: {
        start_time: '2024-01-15T10:00:00Z',
        end_time: '2024-01-15T11:00:00Z',
        attendees: ['team@company.com'],
        location: 'Conference Room A',
        is_recurring: true,
        has_conflicts: false,
        priority: 'high',
      },
      received_at: new Date().toISOString(),
    },
    email: {
      event_type: 'email',
      source: 'gmail',
      title: 'Project Update Required',
      description: 'Hi Miguel, Could you please provide an update on the Caravela AI project? We need to present the progress to stakeholders next week.',
      metadata: {
        sender: 'manager@company.com',
        recipients: ['miguel@company.com'],
        is_urgent: false,
        has_attachments: true,
        is_spam: false,
        email_type: 'work',
      },
      received_at: new Date().toISOString(),
    },
  };

  const handleActionSelect = (suggestion: ActionSuggestion) => {
    setSelectedSuggestion(suggestion);
  };

  const currentEvent = sampleEvents[selectedEvent];

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center">
        <svg viewBox={icons.Brain.viewBox} fill="currentColor" className="h-6 w-6 text-primary mr-3">
          <path d={icons.Brain.path} />
        </svg>
        <div>
          <h2 className="text-xl font-semibold">AI Action Suggestions Demo</h2>
          <p className="text-muted-foreground text-sm">
            See how AI analyzes different types of events and suggests actions
          </p>
        </div>
      </div>

      {/* Event Selector */}
      <div className="glass rounded-lg p-6">
        <h3 className="text-lg font-semibold mb-4">Select Event Type</h3>
        <div className="grid grid-cols-2 gap-4">
          {Object.entries(sampleEvents).map(([key, event]) => (
            <button
              key={key}
              onClick={() => setSelectedEvent(key)}
              className={`p-4 rounded-lg border text-left transition-colors ${
                selectedEvent === key
                  ? 'border-primary bg-primary/10'
                  : 'border-border hover:bg-muted/50'
              }`}
            >
              <div className="font-medium capitalize">{event.event_type.replace('_', ' ')}</div>
              <div className="text-sm text-muted-foreground">{event.source}</div>
            </button>
          ))}
        </div>
      </div>

      {/* Action Suggestions */}
      <ActionSuggestionCard
        event={currentEvent}
        onActionSelect={handleActionSelect}
      />

      {/* Selected Action Details */}
      {selectedSuggestion && (
        <div className="glass rounded-lg p-6">
          <h3 className="text-lg font-semibold mb-4">Selected Action</h3>
          <div className="space-y-4">
            <div className="flex items-center justify-between">
              <div className="flex items-center space-x-3">
                <div className="w-10 h-10 bg-primary/10 rounded-full flex items-center justify-center">
                  <svg viewBox={icons.Zap.viewBox} fill="currentColor" className="h-5 w-5 text-primary">
                    <path d={icons.Zap.path} />
                  </svg>
                </div>
                <div>
                  <div className="font-medium capitalize">{selectedSuggestion.action.replace('_', ' ')}</div>
                  <div className="text-sm text-muted-foreground">
                    {selectedSuggestion.priority} priority • {Math.round(selectedSuggestion.confidence * 100)}% confidence
                  </div>
                </div>
              </div>
            </div>
            
            <div className="p-4 bg-muted/50 rounded-lg">
              <div className="font-medium mb-2">Reasoning:</div>
              <p className="text-sm">{selectedSuggestion.reasoning}</p>
            </div>
            
            {selectedSuggestion.draft_reply && (
              <div className="p-4 bg-primary/10 rounded-lg">
                <div className="font-medium mb-2">Draft Reply:</div>
                <p className="text-sm">{selectedSuggestion.draft_reply}</p>
              </div>
            )}
            
            <div className="flex justify-end space-x-3">
              <button className="px-4 py-2 border border-border rounded-md hover:bg-muted/50">
                Cancel
              </button>
              <button className="px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary/90">
                Execute Action
              </button>
            </div>
          </div>
        </div>
      )}

      {/* How It Works */}
      <div className="glass rounded-lg p-6">
        <h3 className="text-lg font-semibold mb-4">How It Works</h3>
        <div className="space-y-4">
          <div className="flex items-start space-x-3">
            <div className="w-6 h-6 bg-primary/10 rounded-full flex items-center justify-center flex-shrink-0 mt-0.5">
              <span className="text-xs font-medium text-primary">1</span>
            </div>
            <div>
              <div className="font-medium">Event Analysis</div>
              <div className="text-sm text-muted-foreground">
                AI analyzes the event context, metadata, and content to understand the situation
              </div>
            </div>
          </div>
          
          <div className="flex items-start space-x-3">
            <div className="w-6 h-6 bg-primary/10 rounded-full flex items-center justify-center flex-shrink-0 mt-0.5">
              <span className="text-xs font-medium text-primary">2</span>
            </div>
            <div>
              <div className="font-medium">Action Generation</div>
              <div className="text-sm text-muted-foreground">
                Based on the analysis, AI generates relevant actions with confidence scores and reasoning
              </div>
            </div>
          </div>
          
          <div className="flex items-start space-x-3">
            <div className="w-6 h-6 bg-primary/10 rounded-full flex items-center justify-center flex-shrink-0 mt-0.5">
              <span className="text-xs font-medium text-primary">3</span>
            </div>
            <div>
              <div className="font-medium">Smart Suggestions</div>
              <div className="text-sm text-muted-foreground">
                Actions are prioritized and include draft responses when appropriate
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};
