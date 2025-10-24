import React, { useState, useEffect } from 'react';
import { useActionSuggestions, Event, ActionSuggestion } from '../hooks/useAI';
import { icons } from '../icons';

interface ActionSuggestionCardProps {
  event: Event;
  onActionSelect?: (suggestion: ActionSuggestion) => void;
  className?: string;
}

export const ActionSuggestionCard: React.FC<ActionSuggestionCardProps> = ({
  event,
  onActionSelect,
  className = '',
}) => {
  const { suggestActions, loading, error } = useActionSuggestions();
  const [suggestions, setSuggestions] = useState<ActionSuggestion[]>([]);

  useEffect(() => {
    const fetchSuggestions = async () => {
      try {
        const result = await suggestActions(event);
        setSuggestions(result);
      } catch (err) {
        console.error('Failed to fetch suggestions:', err);
      }
    };

    fetchSuggestions();
  }, [event]);

  const getPriorityColor = (priority: string) => {
    switch (priority.toLowerCase()) {
      case 'high':
        return 'text-red-500 bg-red-50 border-red-200';
      case 'medium':
        return 'text-yellow-500 bg-yellow-50 border-yellow-200';
      case 'low':
        return 'text-green-500 bg-green-50 border-green-200';
      default:
        return 'text-gray-500 bg-gray-50 border-gray-200';
    }
  };

  const getActionIcon = (action: string) => {
    switch (action.toLowerCase()) {
      case 'review':
        return icons.Eye;
      case 'approve':
        return icons.CheckCircle;
      case 'request_changes':
        return icons.Edit;
      case 'comment':
        return icons.MessageCircle;
      case 'reply':
        return icons.Reply;
      case 'react':
        return icons.Heart;
      case 'archive':
        return icons.Archive;
      case 'escalate':
        return icons.AlertTriangle;
      case 'accept':
        return icons.Check;
      case 'decline':
        return icons.X;
      case 'reschedule':
        return icons.Calendar;
      case 'prepare':
        return icons.FileText;
      case 'flag':
        return icons.Flag;
      case 'schedule':
        return icons.Clock;
      case 'forward':
        return icons.Send;
      case 'delete':
        return icons.Trash2;
      default:
        return icons.Zap;
    }
  };

  const formatConfidence = (confidence: number) => {
    return `${Math.round(confidence * 100)}%`;
  };

  if (loading) {
    return (
      <div className={`glass rounded-lg p-6 ${className}`}>
        <div className="flex items-center justify-center">
          <div className="animate-spin rounded-full h-6 w-6 border-b-2 border-primary mr-3"></div>
          <span className="text-muted-foreground">Analyzing event...</span>
        </div>
      </div>
    );
  }

  if (error) {
    // Check if the error is due to AI being disabled
    const isAIDisabled = error.includes('AI features are disabled') || error.includes('Please enable AI in settings');
    
    if (isAIDisabled) {
      return (
        <div className={`glass rounded-lg p-6 ${className}`}>
          <div className="text-center">
            <svg viewBox={icons.Settings.viewBox} fill="currentColor" className="h-12 w-12 mx-auto mb-4 text-muted-foreground">
              <path d={icons.Settings.path} />
            </svg>
            <h3 className="text-lg font-semibold mb-2">AI Features Disabled</h3>
            <p className="text-muted-foreground mb-4">
              AI features are currently disabled. Please enable AI in settings to get action suggestions.
            </p>
            <button 
              onClick={() => {
                // Navigate to settings tab - this would need to be passed as a prop or handled by parent
                globalThis.location.hash = '#settings';
              }}
              className="px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary/90 transition-colors"
            >
              Go to Settings
            </button>
          </div>
        </div>
      );
    }
    
    return (
      <div className={`glass rounded-lg p-6 ${className}`}>
        <div className="flex items-center text-destructive">
          <svg viewBox={icons.AlertCircle.viewBox} fill="currentColor" className="h-5 w-5 mr-2">
            <path d={icons.AlertCircle.path} />
          </svg>
          <span className="font-medium">Failed to get suggestions</span>
        </div>
        <p className="text-destructive/80 mt-2 text-sm">{error}</p>
      </div>
    );
  }

  if (suggestions.length === 0) {
    return (
      <div className={`glass rounded-lg p-6 ${className}`}>
        <div className="text-center text-muted-foreground">
          <svg viewBox={icons.Brain.viewBox} fill="currentColor" className="h-8 w-8 mx-auto mb-2">
            <path d={icons.Brain.path} />
          </svg>
          <p>No suggestions available for this event</p>
        </div>
      </div>
    );
  }

  return (
    <div className={`glass rounded-lg p-6 ${className}`}>
      {/* Event Header */}
      <div className="mb-4">
        <div className="flex items-center justify-between">
          <h3 className="text-lg font-semibold">{event.title}</h3>
          <span className="text-xs text-muted-foreground bg-muted px-2 py-1 rounded">
            {event.event_type.replace('_', ' ')}
          </span>
        </div>
        <p className="text-sm text-muted-foreground mt-1">{event.description}</p>
      </div>

      {/* Suggestions */}
      <div className="space-y-3">
        <h4 className="text-sm font-medium text-muted-foreground">Suggested Actions</h4>
        {suggestions.map((suggestion, index) => {
          const icon = getActionIcon(suggestion.action);
          const priorityColor = getPriorityColor(suggestion.priority);
          
          return (
            <div
              key={`suggestion-${suggestion.action}-${index}`}
              className="border rounded-lg p-4 hover:bg-muted/50 transition-colors cursor-pointer"
              onClick={() => onActionSelect?.(suggestion)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  onActionSelect?.(suggestion);
                }
              }}
              role="button"
              tabIndex={0}
            >
              <div className="flex items-start justify-between">
                <div className="flex items-start space-x-3">
                  <div className="flex-shrink-0">
                    <svg viewBox={icon.viewBox} fill="currentColor" className="h-5 w-5 text-primary">
                      <path d={icon.path} />
                    </svg>
                  </div>
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center space-x-2 mb-1">
                      <h5 className="font-medium capitalize">{suggestion.action.replace('_', ' ')}</h5>
                      <span className={`text-xs px-2 py-1 rounded-full border ${priorityColor}`}>
                        {suggestion.priority}
                      </span>
                    </div>
                    <p className="text-sm text-muted-foreground mb-2">{suggestion.reasoning}</p>
                    {suggestion.draft_reply && (
                      <div className="mt-2 p-2 bg-muted/50 rounded text-xs">
                        <span className="font-medium">Draft Reply:</span>
                        <p className="mt-1">{suggestion.draft_reply}</p>
                      </div>
                    )}
                  </div>
                </div>
                <div className="flex-shrink-0 ml-4">
                  <div className="text-right">
                    <div className="text-sm font-medium">{formatConfidence(suggestion.confidence)}</div>
                    <div className="text-xs text-muted-foreground">confidence</div>
                  </div>
                </div>
              </div>
            </div>
          );
        })}
      </div>

      {/* Footer */}
      <div className="mt-4 pt-4 border-t border-border/50">
        <div className="flex items-center justify-between text-xs text-muted-foreground">
          <span>AI-powered suggestions</span>
          <span>{suggestions.length} suggestion{suggestions.length === 1 ? '' : 's'}</span>
        </div>
      </div>
    </div>
  );
};
