import React, { useState } from 'react';
import { useAISettings } from '../hooks/useAISettings';
import { icons } from '../icons';

export const AISettings: React.FC = () => {
  const {
    settings,
    loading,
    error,
    saving,
    toggleAllowAI,
    addToBlacklist,
    removeFromBlacklist,
    clearBlacklist,
    availableIntegrationTypes,
  } = useAISettings();

  const [showAddIntegration, setShowAddIntegration] = useState(false);
  const [selectedIntegration, setSelectedIntegration] = useState('');

  if (loading) {
    return (
      <div className="flex items-center justify-center p-8">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
        <span className="ml-2 text-muted-foreground">Loading AI settings...</span>
      </div>
    );
  }

  if (error) {
    return (
      <div className="p-6 bg-destructive/10 border border-destructive/20 rounded-lg">
        <div className="flex items-center">
          <svg viewBox={icons.AlertCircle.viewBox} fill="currentColor" className="h-5 w-5 text-destructive mr-2">
            <path d={icons.AlertCircle.path} />
          </svg>
          <span className="text-destructive font-medium">Error loading AI settings</span>
        </div>
        <p className="text-destructive/80 mt-2">{error}</p>
      </div>
    );
  }

  if (!settings) {
    return (
      <div className="p-6 text-center text-muted-foreground">
        No AI settings found
      </div>
    );
  }

  const handleAddToBlacklist = async () => {
    if (selectedIntegration && !settings.blacklist.includes(selectedIntegration)) {
      try {
        await addToBlacklist(selectedIntegration);
        setSelectedIntegration('');
        setShowAddIntegration(false);
      } catch (err) {
        console.error('Failed to add integration to blacklist:', err);
      }
    }
  };

  const handleRemoveFromBlacklist = async (integrationType: string) => {
    try {
      await removeFromBlacklist(integrationType);
    } catch (err) {
      console.error('Failed to remove integration from blacklist:', err);
    }
  };

  const handleClearBlacklist = async () => {
    try {
      await clearBlacklist();
    } catch (err) {
      console.error('Failed to clear blacklist:', err);
    }
  };

  const availableForBlacklist = availableIntegrationTypes.filter(
    type => settings.blacklist.indexOf(type) === -1
  );

  return (
    <div className="space-y-6">
      {/* Header */}
      {saving && (
        <div className="flex items-center justify-end text-muted-foreground mb-6">
          <div className="animate-spin rounded-full h-4 w-4 border-b-2 border-primary mr-2"></div>
          <span className="text-sm">Saving...</span>
        </div>
      )}

      {/* AI Enable/Disable Toggle */}
      <div className="glass rounded-lg p-6">
        <div className="flex items-center justify-between">
          <div className="flex items-center">
            <svg viewBox={icons.Brain.viewBox} fill="currentColor" className="h-6 w-6 text-primary mr-3">
              <path d={icons.Brain.path} />
            </svg>
            <div>
              <h3 className="text-lg font-semibold">AI Features</h3>
              <p className="text-muted-foreground text-sm">
                Enable or disable AI processing across all integrations
              </p>
            </div>
          </div>
          <button
            onClick={toggleAllowAI}
            disabled={saving}
            className={`w-11 h-6 rounded-full relative transition-colors ${
              settings.allow_ai ? 'bg-caravela-teal' : 'bg-muted'
            } ${saving ? 'opacity-50 cursor-not-allowed' : ''}`}
          >
            <div className={`w-4 h-4 bg-white rounded-full absolute top-1 transition-all ${
              settings.allow_ai ? 'right-1' : 'left-1'
            }`}></div>
          </button>
        </div>
        
        <div className="mt-4 p-3 rounded-md bg-muted/50">
          <div className="flex items-center">
            <svg viewBox={icons.Info.viewBox} fill="currentColor" className="h-4 w-4 text-muted-foreground mr-2">
              <path d={icons.Info.path} />
            </svg>
            <span className="text-sm text-muted-foreground">
              {settings.allow_ai
                ? 'AI features are enabled. AI will process data from non-blacklisted integrations.'
                : 'AI features are disabled. No AI processing will occur.'}
            </span>
          </div>
        </div>
      </div>

      {/* Integration Blacklist */}
      <div className="glass rounded-lg p-6">
        <div className="flex items-center justify-between mb-4">
          <div className="flex items-center">
            <svg viewBox={icons.Shield.viewBox} fill="currentColor" className="h-6 w-6 text-accent mr-3">
              <path d={icons.Shield.path} />
            </svg>
            <div>
              <h3 className="text-lg font-semibold">Integration Blacklist</h3>
              <p className="text-muted-foreground text-sm">
                Exclude specific integrations from AI processing
              </p>
            </div>
          </div>
          {settings.blacklist.length > 0 && (
            <button
              onClick={handleClearBlacklist}
              disabled={saving}
              className="text-sm text-destructive hover:text-destructive/80 disabled:opacity-50"
            >
              Clear All
            </button>
          )}
        </div>

        {/* Current Blacklist */}
        {settings.blacklist.length > 0 ? (
          <div className="space-y-2 mb-4">
            {settings.blacklist.map((integrationType) => (
              <div
                key={integrationType}
                className="flex items-center justify-between p-3 bg-destructive/10 border border-destructive/20 rounded-md"
              >
                <div className="flex items-center">
                  <svg viewBox={icons.X.viewBox} fill="currentColor" className="h-4 w-4 text-destructive mr-2">
                    <path d={icons.X.path} />
                  </svg>
                  <span className="font-medium capitalize">{integrationType}</span>
                </div>
                <button
                  onClick={() => handleRemoveFromBlacklist(integrationType)}
                  disabled={saving}
                  className="text-destructive hover:text-destructive/80 disabled:opacity-50"
                >
                  <svg viewBox={icons.Trash2.viewBox} fill="currentColor" className="h-4 w-4">
                    <path d={icons.Trash2.path} />
                  </svg>
                </button>
              </div>
            ))}
          </div>
        ) : (
          <div className="p-4 text-center text-muted-foreground bg-muted/30 rounded-md mb-4">
            <svg viewBox={icons.CheckCircle.viewBox} fill="currentColor" className="h-8 w-8 mx-auto mb-2 text-green-500">
              <path d={icons.CheckCircle.path} />
            </svg>
            <p>No integrations are blacklisted. AI will process all integrations.</p>
          </div>
        )}

        {/* Add to Blacklist */}
        {availableForBlacklist.length > 0 && (
          <div>
            {!showAddIntegration ? (
              <button
                onClick={() => setShowAddIntegration(true)}
                disabled={saving}
                className="flex items-center px-4 py-2 text-sm font-medium text-primary hover:text-primary/80 disabled:opacity-50"
              >
                <svg viewBox={icons.Plus.viewBox} fill="currentColor" className="h-4 w-4 mr-2">
                  <path d={icons.Plus.path} />
                </svg>
                Add Integration to Blacklist
              </button>
            ) : (
              <div className="flex items-center space-x-2">
                <select
                  value={selectedIntegration}
                  onChange={(e) => setSelectedIntegration(e.target.value)}
                  disabled={saving}
                  className="flex-1 px-3 py-2 border border-input rounded-md bg-background text-foreground focus:outline-none focus:ring-2 focus:ring-ring disabled:opacity-50"
                >
                  <option value="">Select an integration...</option>
                  {availableForBlacklist.map((type) => (
                    <option key={type} value={type}>
                      {type.charAt(0).toUpperCase() + type.slice(1)}
                    </option>
                  ))}
                </select>
                <button
                  onClick={handleAddToBlacklist}
                  disabled={!selectedIntegration || saving}
                  className="px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  Add
                </button>
                <button
                  onClick={() => {
                    setShowAddIntegration(false);
                    setSelectedIntegration('');
                  }}
                  disabled={saving}
                  className="px-4 py-2 border border-input rounded-md hover:bg-muted disabled:opacity-50"
                >
                  Cancel
                </button>
              </div>
            )}
          </div>
        )}
      </div>

      {/* Settings Info */}
      <div className="glass rounded-lg p-4">
        <div className="flex items-start">
          <svg viewBox={icons.Clock.viewBox} fill="currentColor" className="h-5 w-5 text-muted-foreground mr-3 mt-0.5">
            <path d={icons.Clock.path} />
          </svg>
          <div className="text-sm text-muted-foreground">
            <p className="font-medium mb-1">Last Updated</p>
            <p>{new Date(settings.updated_at).toLocaleString()}</p>
          </div>
        </div>
      </div>
    </div>
  );
};
