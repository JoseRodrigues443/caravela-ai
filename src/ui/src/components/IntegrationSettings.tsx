import React, { useState, useEffect, useMemo } from 'react';
import { apiClient, Service, type IntegrationSettings } from '../api/client';
import { icons } from '../icons';
import { getAppMode, type AppMode } from '../config';

interface IntegrationSettingsProps {
  service: Service;
  onClose: () => void;
}

export const IntegrationSettingsModal: React.FC<IntegrationSettingsProps> = ({ service, onClose }) => {
  const [settings, setSettings] = useState<IntegrationSettings | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [hasSettings, setHasSettings] = useState(false);

  // Form state
  const [enabled, setEnabled] = useState(true);
  const [fetchInterval, setFetchInterval] = useState('2h');
  const [customSettings, setCustomSettings] = useState<Record<string, any>>({});

  const appMode: AppMode = getAppMode();

  const fetchIntervalOptions = useMemo(() => {
    const base = [
      { value: '15m', label: 'Every 15 minutes' },
      { value: '30m', label: 'Every 30 minutes' },
      { value: '1h', label: 'Every hour' },
      { value: '2h', label: 'Every 2 hours' },
      { value: '6h', label: 'Every 6 hours' },
      { value: '12h', label: 'Every 12 hours' },
      { value: '24h', label: 'Daily' },
    ];
    if (appMode === 'dev') {
      return [{ value: '1m', label: 'Every 1 min' }, ...base];
    }
    return base;
  }, [appMode]);

  const fetchSettings = async () => {
    try {
      setLoading(true);
      setError(null);
      const settingsData = await apiClient.getIntegrationSettings(service.id);
      
      setSettings(settingsData);
      setHasSettings(true);
      setEnabled(settingsData.enabled);
      {
        const mode = getAppMode();
        let interval = settingsData.fetch_interval;
        if (interval === '1m' && mode !== 'dev') {
          interval = '15m';
        }
        setFetchInterval(interval);
      }
      setCustomSettings(settingsData.custom_settings || {});
    } catch (err: any) {
      if (err.message?.includes('404') || err.message?.includes('not found')) {
        // No settings exist yet
        setHasSettings(false);
        setSettings(null);
        
        // Set defaults based on service type
        const defaultInterval = getDefaultInterval(service.type);
        setFetchInterval(defaultInterval);
        setEnabled(true);
        setCustomSettings({});
      } else {
        console.error('Failed to fetch integration settings:', err);
        setError('Failed to load settings');
      }
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchSettings();
  }, [service.id]);

  const getDefaultInterval = (serviceType: string): string => {
    // Default intervals based on service type
    switch (serviceType.toLowerCase()) {
      case 'github':
        return '1h';
      case 'gitlab':
        return '2h';
      case 'jira':
        return '4h';
      case 'slack':
        return '30m';
      default:
        return '2h';
    }
  };

  const handleSave = async () => {
    try {
      setSaving(true);
      setError(null);

      if (fetchInterval === '1m' && getAppMode() !== 'dev') {
        setError('1 minute fetch requires CARAVELA_ENV=dev in .env');
        return;
      }

      const settingsData = {
        fetch_interval: fetchInterval,
        enabled: enabled,
        custom_settings: customSettings,
      };

      let savedSettings: IntegrationSettings;

      if (hasSettings && settings) {
        // Update existing settings
        savedSettings = await apiClient.updateIntegrationSettings(service.id, settingsData);
      } else {
        // Create new settings
        savedSettings = await apiClient.createIntegrationSettings(service.id, settingsData);
        setHasSettings(true);
      }

      setSettings(savedSettings);
      onClose();
    } catch (err: any) {
      console.error('Failed to save integration settings:', err);
      setError(err.message || 'Failed to save settings');
    } finally {
      setSaving(false);
    }
  };

  const handleTriggerFetch = async () => {
    try {
      setSaving(true);
      await apiClient.triggerFetch(service.id);
      // Refresh settings to get updated last fetch time
      await fetchSettings();
      // Close the modal after successful fetch
      onClose();
    } catch (err: any) {
      console.error('Failed to trigger fetch:', err);
      setError(err.message || 'Failed to trigger fetch');
    } finally {
      setSaving(false);
    }
  };

  const handleCustomSettingChange = (key: string, value: any) => {
    setCustomSettings(prev => ({
      ...prev,
      [key]: value
    }));
  };

  const formatLastFetchTime = (timestamp?: string): string => {
    if (!timestamp) return 'Never';
    
    const date = new Date(timestamp);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffMins = Math.floor(diffMs / 60000);
    const diffHours = Math.floor(diffMins / 60);
    const diffDays = Math.floor(diffHours / 24);

    if (diffMins < 1) return 'Just now';
    if (diffMins < 60) return `${diffMins} minutes ago`;
    if (diffHours < 24) return `${diffHours} hours ago`;
    return `${diffDays} days ago`;
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'success':
        return 'text-green-600';
      case 'error':
        return 'text-red-600';
      case 'running':
        return 'text-blue-600';
      default:
        return 'text-gray-500';
    }
  };

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'success':
        return icons.CheckCircle;
      case 'error':
        return icons.AlertCircle;
      case 'running':
        return icons.Clock;
      default:
        return icons.Clock;
    }
  };

  if (loading) {
    return (
      <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
        <div className="bg-background p-6 rounded-lg max-w-md w-full mx-4">
          <div className="flex items-center justify-center">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
            <span className="ml-3 text-muted-foreground">Loading settings...</span>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div className="bg-background p-6 rounded-lg max-w-lg w-full mx-4 max-h-[90vh] overflow-y-auto">
        <div className="flex items-center justify-between mb-6">
          <h2 className="text-lg font-semibold">Integration Settings</h2>
          <button 
            onClick={onClose}
            className="text-muted-foreground hover:text-foreground"
          >
            <svg viewBox={icons.X.viewBox} fill="currentColor" className="h-5 w-5">
              <path d={icons.X.path} />
            </svg>
          </button>
        </div>

        <div className="mb-6">
          <div className="flex items-center mb-2">
            <div className="w-8 h-8 bg-primary/10 rounded-lg flex items-center justify-center mr-3">
              <svg viewBox="0 0 24 24" fill="currentColor" className="w-4 h-4 text-primary">
                <path d="M12 2L2 7L12 12L22 7L12 2Z" />
              </svg>
            </div>
            <div>
              <h3 className="font-medium">{service.name}</h3>
              <p className="text-sm text-muted-foreground capitalize">{service.type}</p>
            </div>
          </div>
        </div>

        {error && (
          <div className="mb-4 p-3 bg-destructive/10 border border-destructive/20 rounded-lg">
            <div className="flex items-center">
              <svg viewBox={icons.AlertCircle.viewBox} fill="currentColor" className="h-4 w-4 text-destructive mr-2">
                <path d={icons.AlertCircle.path} />
              </svg>
              <span className="text-sm text-destructive">{error}</span>
            </div>
          </div>
        )}

        {/* Fetch Status */}
        {settings && (
          <div className="mb-6 p-4 border rounded-lg">
            <h4 className="font-medium mb-3">Fetch Status</h4>
            <div className="space-y-2">
              <div className="flex items-center justify-between">
                <span className="text-sm text-muted-foreground">Last Fetch:</span>
                <span className="text-sm">{formatLastFetchTime(settings.last_fetch_time)}</span>
              </div>
              <div className="flex items-center justify-between">
                <span className="text-sm text-muted-foreground">Status:</span>
                <div className="flex items-center">
                  <svg 
                    viewBox={getStatusIcon(settings.last_fetch_status).viewBox} 
                    fill="currentColor" 
                    className={`h-4 w-4 mr-2 ${getStatusColor(settings.last_fetch_status)}`}
                  >
                    <path d={getStatusIcon(settings.last_fetch_status).path} />
                  </svg>
                  <span className={`text-sm capitalize ${getStatusColor(settings.last_fetch_status)}`}>
                    {settings.last_fetch_status}
                  </span>
                </div>
              </div>
              {settings.last_fetch_error && (
                <div className="mt-2 p-2 bg-destructive/5 rounded text-sm text-destructive">
                  {settings.last_fetch_error}
                </div>
              )}
            </div>
          </div>
        )}

        <div className="space-y-6">
          {/* Enable/Disable */}
          <div className="flex items-center justify-between">
            <div>
              <label className="font-medium">Auto Fetch</label>
              <p className="text-sm text-muted-foreground">Automatically fetch data at regular intervals</p>
            </div>
            <button
              onClick={() => setEnabled(!enabled)}
              className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors ${
                enabled ? 'bg-primary' : 'bg-muted'
              }`}
            >
              <span
                className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
                  enabled ? 'translate-x-6' : 'translate-x-1'
                }`}
              />
            </button>
          </div>

          {/* Fetch Interval */}
          <div>
            <label className="block font-medium mb-2">Fetch Interval</label>
            <select 
              value={fetchInterval}
              onChange={(e) => setFetchInterval(e.target.value)}
              className="w-full px-3 py-2 border border-border rounded-lg bg-background"
              disabled={!enabled}
            >
              {fetchIntervalOptions.map(option => (
                <option key={option.value} value={option.value}>
                  {option.label}
                </option>
              ))}
            </select>
            <p className="text-sm text-muted-foreground mt-1">
              How often to automatically fetch new data
            </p>
          </div>

          {/* Integration-specific settings */}
          {service.type === 'github' && (
            <div className="space-y-4">
              <h4 className="font-medium">GitHub Settings</h4>
              <div className="flex items-center justify-between">
                <div>
                  <label className="font-medium text-sm">Include Public Repositories</label>
                  <p className="text-sm text-muted-foreground">Include public repositories in data fetching</p>
                </div>
                <button
                  onClick={() => handleCustomSettingChange('includePublicRepos', !customSettings.includePublicRepos)}
                  className={`relative inline-flex h-5 w-9 items-center rounded-full transition-colors ${
                    customSettings.includePublicRepos !== false ? 'bg-primary' : 'bg-muted'
                  }`}
                >
                  <span
                    className={`inline-block h-3 w-3 transform rounded-full bg-white transition-transform ${
                      customSettings.includePublicRepos !== false ? 'translate-x-5' : 'translate-x-1'
                    }`}
                  />
                </button>
              </div>
              <div>
                <label className="block font-medium text-sm mb-1">Max Issues Per Repository</label>
                <input
                  type="number"
                  min="1"
                  max="1000"
                  value={customSettings.maxIssuesPerRepo || 100}
                  onChange={(e) => handleCustomSettingChange('maxIssuesPerRepo', parseInt(e.target.value))}
                  className="w-full px-3 py-2 border border-border rounded-lg bg-background text-sm"
                />
                <p className="text-sm text-muted-foreground mt-1">
                  Maximum number of issues to fetch per repository (1-1000)
                </p>
              </div>
            </div>
          )}

          {service.type === 'gitlab' && (
            <div className="space-y-4">
              <h4 className="font-medium">GitLab Settings</h4>
              <div className="flex items-center justify-between">
                <div>
                  <label className="font-medium text-sm">Include Internal Projects</label>
                  <p className="text-sm text-muted-foreground">Include internal projects in data fetching</p>
                </div>
                <button
                  onClick={() => handleCustomSettingChange('includeInternalProjects', !customSettings.includeInternalProjects)}
                  className={`relative inline-flex h-5 w-9 items-center rounded-full transition-colors ${
                    customSettings.includeInternalProjects !== false ? 'bg-primary' : 'bg-muted'
                  }`}
                >
                  <span
                    className={`inline-block h-3 w-3 transform rounded-full bg-white transition-transform ${
                      customSettings.includeInternalProjects !== false ? 'translate-x-5' : 'translate-x-1'
                    }`}
                  />
                </button>
              </div>
              <div className="flex items-center justify-between">
                <div>
                  <label className="font-medium text-sm">Fetch Pipeline Data</label>
                  <p className="text-sm text-muted-foreground">Include CI/CD pipeline information</p>
                </div>
                <button
                  onClick={() => handleCustomSettingChange('fetchPipelineData', !customSettings.fetchPipelineData)}
                  className={`relative inline-flex h-5 w-9 items-center rounded-full transition-colors ${
                    customSettings.fetchPipelineData ? 'bg-primary' : 'bg-muted'
                  }`}
                >
                  <span
                    className={`inline-block h-3 w-3 transform rounded-full bg-white transition-transform ${
                      customSettings.fetchPipelineData ? 'translate-x-5' : 'translate-x-1'
                    }`}
                  />
                </button>
              </div>
            </div>
          )}
        </div>

        <div className="flex gap-3 pt-6 mt-6 border-t border-border">
          <button
            onClick={onClose}
            className="flex-1 px-4 py-2 border border-border rounded-lg hover:bg-muted transition-colors"
            disabled={saving}
          >
            Cancel
          </button>
          
          {hasSettings && (
            <button
              onClick={handleTriggerFetch}
              className="px-4 py-2 border border-primary text-primary rounded-lg hover:bg-primary/10 transition-colors disabled:opacity-50"
              disabled={saving}
            >
              {saving ? 'Triggering...' : 'Trigger Fetch'}
            </button>
          )}
          
          <button
            onClick={handleSave}
            className="flex-1 px-4 py-2 bg-primary text-primary-foreground rounded-lg hover:bg-primary/90 transition-colors disabled:opacity-50"
            disabled={saving}
          >
            {saving ? 'Saving...' : 'Save Settings'}
          </button>
        </div>
      </div>
    </div>
  );
};
