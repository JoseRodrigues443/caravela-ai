import React, { useState, useEffect } from 'react';
import { useAIConfig, useAIHealth, useAIModels, useAIResources, AIConfig } from '../hooks/useAI';
import { apiClient } from '../api/client';
import { formatBytes } from '../lib/formatBytes';
import { ollamaNameMatches, rowIsInLoadedSet, rowIsProtected } from '../lib/ollamaModelMatch';
import { AIResourcePanel } from './AIResourcePanel';
import { icons } from '../icons';

export const EnhancedAISettings: React.FC = () => {
  const { config, loading, error, saving, updateConfig } = useAIConfig();
  const { health, checkHealth } = useAIHealth();
  const {
    models,
    meta: modelsMeta,
    pullModel,
    deleteModel,
    loading: modelsLoading,
    loadModels,
  } = useAIModels();
  const [deletingModelId, setDeletingModelId] = useState<string | null>(null);
  const {
    stats: resourceStats,
    loading: resourcesLoading,
    error: resourcesError,
    refresh: refreshResources,
  } = useAIResources();
  
  const [showModelDownload, setShowModelDownload] = useState(false);
  const [selectedModel, setSelectedModel] = useState('');
  const [pullSuggestions, setPullSuggestions] = useState<string[]>([]);

  useEffect(() => {
    if (!showModelDownload) return;
    let cancelled = false;
    apiClient
      .getRecommendedPullTags()
      .then((r) => {
        if (!cancelled) setPullSuggestions(r.tags || []);
      })
      .catch(() => {
        if (!cancelled) setPullSuggestions([]);
      });
    return () => {
      cancelled = true;
    };
  }, [showModelDownload]);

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

  if (!config) {
    return (
      <div className="p-6 text-center text-muted-foreground">
        No AI configuration found
      </div>
    );
  }

  const handleModeChange = async (mode: string) => {
    const newConfig: AIConfig = {
      ...config,
      mode,
    };
    await updateConfig(newConfig);
  };

  const handlePrivacyModeToggle = async () => {
    const newConfig: AIConfig = {
      ...config,
      privacy_mode: !config.privacy_mode,
    };
    await updateConfig(newConfig);
  };

  const handleModelChange = async (model: string) => {
    const newConfig: AIConfig = {
      ...config,
      local_model: model,
    };
    await updateConfig(newConfig);
  };

  const handlePullModel = async () => {
    if (!selectedModel) return;
    
    try {
      await pullModel(selectedModel);
      await refreshResources();
      setShowModelDownload(false);
      setSelectedModel('');
    } catch (err) {
      console.error('Failed to pull model:', err);
    }
  };

  const getHealthColor = (status: string) => {
    switch (status) {
      case 'healthy':
        return 'text-green-500';
      case 'unhealthy':
        return 'text-red-500';
      default:
        return 'text-gray-500';
    }
  };

  const getHealthIcon = (status: string) => {
    switch (status) {
      case 'healthy':
        return icons.CheckCircle;
      case 'unhealthy':
        return icons.XCircle;
      default:
        return icons.AlertCircle;
    }
  };

  return (
    <div className="space-y-6">
      {/* Header */}
      {saving && (
        <div className="flex items-center justify-end text-muted-foreground mb-6">
          <div className="animate-spin rounded-full h-4 w-4 border-b-2 border-primary mr-2"></div>
          <span className="text-sm">Saving...</span>
        </div>
      )}

      {/* Provider Mode Selection */}
      <div className="glass rounded-lg p-6">
        <div className="flex items-center mb-4">
          <svg viewBox={icons.Settings.viewBox} fill="currentColor" className="h-6 w-6 text-primary mr-3">
            <path d={icons.Settings.path} />
          </svg>
          <div>
            <h3 className="text-lg font-semibold">AI Provider Mode</h3>
            <p className="text-muted-foreground text-sm">
              Choose which AI provider to use for processing
            </p>
          </div>
        </div>

        <div className="grid grid-cols-2 gap-4">
          {[
            { value: 'local', label: 'Local (Ollama)', description: 'Run AI models locally' },
            { value: 'cloud', label: 'Cloud (Mocked)', description: 'Use cloud AI services' },
            { value: 'auto', label: 'Auto', description: 'Automatically choose best provider' },
            { value: 'enterprise', label: 'Enterprise', description: 'Use enterprise AI services' },
          ].map((mode) => (
            <button
              key={mode.value}
              onClick={() => handleModeChange(mode.value)}
              disabled={saving}
              className={`p-4 rounded-lg border text-left transition-colors ${
                config.mode === mode.value
                  ? 'border-primary bg-primary/10'
                  : 'border-border hover:bg-muted/50'
              } ${saving ? 'opacity-50 cursor-not-allowed' : ''}`}
            >
              <div className="font-medium">{mode.label}</div>
              <div className="text-sm text-muted-foreground">{mode.description}</div>
            </button>
          ))}
        </div>
      </div>

      {/* Privacy Mode */}
      <div className="glass rounded-lg p-6">
        <div className="flex items-center justify-between">
          <div className="flex items-center">
            <svg viewBox={icons.Shield.viewBox} fill="currentColor" className="h-6 w-6 text-accent mr-3">
              <path d={icons.Shield.path} />
            </svg>
            <div>
              <h3 className="text-lg font-semibold">Privacy Mode</h3>
              <p className="text-muted-foreground text-sm">
                Keep all data processing local (recommended)
              </p>
            </div>
          </div>
          <button
            onClick={handlePrivacyModeToggle}
            disabled={saving}
            className={`w-11 h-6 rounded-full relative transition-colors ${
              config.privacy_mode ? 'bg-caravela-teal' : 'bg-muted'
            } ${saving ? 'opacity-50 cursor-not-allowed' : ''}`}
          >
            <div className={`w-4 h-4 bg-white rounded-full absolute top-1 transition-all ${
              config.privacy_mode ? 'right-1' : 'left-1'
            }`}></div>
          </button>
        </div>
      </div>

      {/* Local Model Selection */}
      {config.mode === 'local' && (
        <div className="glass rounded-lg p-6">
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center">
              <svg viewBox={icons.Cpu.viewBox} fill="currentColor" className="h-6 w-6 text-primary mr-3">
                <path d={icons.Cpu.path} />
              </svg>
              <div>
                <h3 className="text-lg font-semibold">Local Model</h3>
                <p className="text-muted-foreground text-sm">
                  Choose the AI model to run locally
                </p>
              </div>
            </div>
            <div className="flex gap-2">
              <button
                type="button"
                onClick={() => {
                  void loadModels();
                  void refreshResources();
                }}
                disabled={saving || modelsLoading}
                className="px-4 py-2 border border-border rounded-md hover:bg-muted/50 disabled:opacity-50"
              >
                {modelsLoading ? 'Refreshing…' : 'Refresh list'}
              </button>
              <button
                onClick={() => setShowModelDownload(true)}
                disabled={saving}
                className="px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary/90 disabled:opacity-50"
              >
                Download Model
              </button>
            </div>
          </div>

          <div className="space-y-2">
            {models
              .filter(model => model.provider === 'ollama')
              .map((model) => {
                const selected = ollamaNameMatches(config.local_model, model.id);
                const isEmbed = ollamaNameMatches(modelsMeta.embedding_model, model.id);
                const inRAM = rowIsInLoadedSet(model.id, modelsMeta.loaded_model_ids);
                const protectedRow = rowIsProtected(model.id, modelsMeta.local_model, modelsMeta.embedding_model);
                return (
                  <div
                    key={model.id}
                    className={`flex gap-2 rounded-lg border transition-colors ${
                      selected
                        ? 'border-primary bg-primary/10'
                        : 'border-border hover:bg-muted/50'
                    } ${saving ? 'opacity-50' : ''}`}
                  >
                    <button
                      type="button"
                      onClick={() => handleModelChange(model.id)}
                      disabled={saving}
                      className="flex-1 min-w-0 p-3 text-left"
                    >
                      <div className="flex items-start justify-between gap-3">
                        <div className="min-w-0">
                          <div className="font-medium truncate">{model.name}</div>
                          <div className="flex flex-wrap gap-1 mt-1">
                            {selected && (
                              <span className="text-[0.65rem] px-1.5 py-0.5 rounded bg-primary/20 text-primary">Chat</span>
                            )}
                            {isEmbed && (
                              <span className="text-[0.65rem] px-1.5 py-0.5 rounded bg-muted border border-border">Embeddings</span>
                            )}
                            {inRAM && (
                              <span className="text-[0.65rem] px-1.5 py-0.5 rounded bg-amber-500/15 text-amber-700 dark:text-amber-400">In RAM</span>
                            )}
                          </div>
                          <div className="text-sm text-muted-foreground mt-1">
                            <span className="font-medium text-foreground tabular-nums">
                              {model.size > 0 ? formatBytes(model.size) : '—'}
                            </span>
                            <span className="text-xs"> on disk</span>
                            {' · '}
                            {model.available ? 'Available' : 'Not downloaded'}
                          </div>
                        </div>
                        {selected && (
                          <svg viewBox={icons.CheckCircle.viewBox} fill="currentColor" className="h-5 w-5 shrink-0 text-primary">
                            <path d={icons.CheckCircle.path} />
                          </svg>
                        )}
                      </div>
                    </button>
                    {!protectedRow ? (
                      <button
                        type="button"
                        title="Remove from disk"
                        disabled={saving || modelsLoading || deletingModelId === model.id}
                        className="shrink-0 px-3 rounded-r-lg border-l border-border text-destructive hover:bg-destructive/10 disabled:opacity-50"
                        onClick={async (e) => {
                          e.preventDefault();
                          e.stopPropagation();
                          if (!window.confirm(`Remove “${model.id}” from disk? This cannot be undone.`)) return;
                          setDeletingModelId(model.id);
                          try {
                            await deleteModel(model.id);
                            await refreshResources();
                          } catch {
                            /* error on hook */
                          } finally {
                            setDeletingModelId(null);
                          }
                        }}
                      >
                        <svg viewBox={icons.Trash2.viewBox} fill="currentColor" className="h-4 w-4 mx-auto">
                          <path d={icons.Trash2.path} />
                        </svg>
                      </button>
                    ) : (
                      <div className="shrink-0 px-2 flex items-center text-[0.65rem] text-muted-foreground border-l border-border">
                        In use
                      </div>
                    )}
                  </div>
                );
              })}
          </div>

          <div className="mt-6">
            <AIResourcePanel
              stats={resourceStats}
              loading={resourcesLoading}
              error={resourcesError}
              onRefresh={refreshResources}
            />
          </div>
        </div>
      )}

      {/* Provider Health Status */}
      <div className="glass rounded-lg p-6">
        <div className="flex items-center justify-between mb-4">
          <div className="flex items-center">
            <svg viewBox={icons.Activity.viewBox} fill="currentColor" className="h-6 w-6 text-primary mr-3">
              <path d={icons.Activity.path} />
            </svg>
            <div>
              <h3 className="text-lg font-semibold">Provider Health</h3>
              <p className="text-muted-foreground text-sm">
                Status of AI providers
              </p>
            </div>
          </div>
          <button
            onClick={checkHealth}
            className="px-3 py-1 text-sm border border-border rounded-md hover:bg-muted/50"
          >
            Refresh
          </button>
        </div>

        <div className="grid grid-cols-3 gap-4">
          {Object.entries(health || {}).map(([provider, status]) => {
            const icon = getHealthIcon(status);
            const color = getHealthColor(status);
            
            return (
              <div key={provider} className="text-center">
                <svg viewBox={icon.viewBox} fill="currentColor" className={`h-6 w-6 mx-auto mb-2 ${color}`}>
                  <path d={icon.path} />
                </svg>
                <div className="text-sm font-medium capitalize">{provider}</div>
                <div className={`text-xs ${color}`}>{status}</div>
              </div>
            );
          })}
        </div>
      </div>

      {/* Model Download Modal */}
      {showModelDownload && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <div className="bg-background border border-border rounded-lg p-6 w-full max-w-md">
            <h3 className="text-lg font-semibold mb-4">Download AI Model</h3>
            
            <div className="space-y-4">
              <div>
                <label className="block text-sm font-medium mb-2" htmlFor="pull-model-input">
                  Model tag
                </label>
                <input
                  id="pull-model-input"
                  list="caravela-pull-suggestions"
                  value={selectedModel}
                  onChange={(e) => setSelectedModel(e.target.value.trim())}
                  placeholder="e.g. llama3.2:3b"
                  className="w-full p-3 border border-border rounded-md bg-background font-mono text-sm"
                />
                <datalist id="caravela-pull-suggestions">
                  {pullSuggestions.map((tag) => (
                    <option key={tag} value={tag} />
                  ))}
                </datalist>
                <p className="text-xs text-muted-foreground mt-2">
                  Suggestions from the server; you can type any Ollama library tag.
                </p>
              </div>
              
              <div className="flex justify-end space-x-3">
                <button
                  onClick={() => {
                    setShowModelDownload(false);
                    setSelectedModel('');
                  }}
                  className="px-4 py-2 border border-border rounded-md hover:bg-muted/50"
                >
                  Cancel
                </button>
                <button
                  onClick={handlePullModel}
                  disabled={!selectedModel || modelsLoading}
                  className="px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary/90 disabled:opacity-50"
                >
                  {modelsLoading ? 'Downloading...' : 'Download'}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
