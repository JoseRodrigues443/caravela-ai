import { useState, useEffect } from 'react';
import { apiClient, AISettings, AISettingsUpdateRequest } from '../api/client';

export function useAISettings() {
  const [settings, setSettings] = useState<AISettings | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  // Load AI settings on mount
  useEffect(() => {
    loadSettings();
  }, []);

  const loadSettings = async () => {
    try {
      setLoading(true);
      setError(null);
      const aiSettings = await apiClient.getAISettings();
      setSettings(aiSettings);
    } catch (err) {
      console.error('Failed to load AI settings:', err);
      setError(err instanceof Error ? err.message : 'Failed to load AI settings');
    } finally {
      setLoading(false);
    }
  };

  const updateSettings = async (updates: AISettingsUpdateRequest) => {
    try {
      setSaving(true);
      setError(null);
      const updatedSettings = await apiClient.updateAISettings(updates);
      setSettings(updatedSettings);
      return updatedSettings;
    } catch (err) {
      console.error('Failed to update AI settings:', err);
      const errorMessage = err instanceof Error ? err.message : 'Failed to update AI settings';
      setError(errorMessage);
      throw new Error(errorMessage);
    } finally {
      setSaving(false);
    }
  };

  const toggleAllowAI = async () => {
    if (!settings) return;
    await updateSettings({ allow_ai: !settings.allow_ai });
  };

  const updateBlacklist = async (blacklist: string[]) => {
    await updateSettings({ blacklist });
  };

  const addToBlacklist = async (integrationType: string) => {
    if (!settings) return;
    const newBlacklist = [...settings.blacklist];
    if (!newBlacklist.includes(integrationType)) {
      newBlacklist.push(integrationType);
      await updateBlacklist(newBlacklist);
    }
  };

  const removeFromBlacklist = async (integrationType: string) => {
    if (!settings) return;
    const newBlacklist = settings.blacklist.filter(type => type !== integrationType);
    await updateBlacklist(newBlacklist);
  };

  const clearBlacklist = async () => {
    await updateBlacklist([]);
  };

  // Available integration types for blacklist
  const availableIntegrationTypes = [
    'github',
    'gitlab', 
    'slack',
    'jira',
    'zapier',
    'n8n',
    'mcp',
  ];

  return {
    settings,
    loading,
    error,
    saving,
    loadSettings,
    updateSettings,
    toggleAllowAI,
    updateBlacklist,
    addToBlacklist,
    removeFromBlacklist,
    clearBlacklist,
    availableIntegrationTypes,
  };
}

