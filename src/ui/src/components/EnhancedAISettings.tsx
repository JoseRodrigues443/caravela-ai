import React, { useState } from 'react';
import { useAIConfig, useAIHealth, useAIModels, AIConfig } from '../hooks/useAI';
import { icons } from '../icons';

export const EnhancedAISettings: React.FC = () => {
  const { config, loading, error, saving, updateConfig } = useAIConfig();
  const { health, checkHealth } = useAIHealth();
  const { models, pullModel, loading: modelsLoading } = useAIModels();
  
  const [showModelDownload, setShowModelDownload] = useState(false);
  const [selectedModel, setSelectedModel] = useState('');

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

  const formatModelSize = (size: number) => {
    if (size === 0) return 'Cloud model';
    const gb = size / (1024 * 1024 * 1024);
    return `${gb.toFixed(1)} GB`;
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
            <button
              onClick={() => setShowModelDownload(true)}
              disabled={saving}
              className="px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary/90 disabled:opacity-50"
            >
              Download Model
            </button>
          </div>

          <div className="space-y-2">
            {models
              .filter(model => model.provider === 'ollama')
              .map((model) => (
                <button
                  key={model.id}
                  onClick={() => handleModelChange(model.id)}
                  disabled={saving}
                  className={`w-full p-3 rounded-lg border text-left transition-colors ${
                    config.local_model === model.id
                      ? 'border-primary bg-primary/10'
                      : 'border-border hover:bg-muted/50'
                  } ${saving ? 'opacity-50 cursor-not-allowed' : ''}`}
                >
                  <div className="flex items-center justify-between">
                    <div>
                      <div className="font-medium">{model.name}</div>
                      <div className="text-sm text-muted-foreground">
                        {formatModelSize(model.size)} • {model.available ? 'Available' : 'Not downloaded'}
                      </div>
                    </div>
                    {config.local_model === model.id && (
                      <svg viewBox={icons.CheckCircle.viewBox} fill="currentColor" className="h-5 w-5 text-primary">
                        <path d={icons.CheckCircle.path} />
                      </svg>
                    )}
                  </div>
                </button>
              ))}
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
                <label className="block text-sm font-medium mb-2">Select Model</label>
                <select
                  value={selectedModel}
                  onChange={(e) => setSelectedModel(e.target.value)}
                  className="w-full p-3 border border-border rounded-md bg-background"
                >
                  <option value="">Choose a model...</option>
                  <option value="llama3.2:3b">Llama 3.2 3B (~2GB)</option>
                  <option value="phi3.5:3.8b">Phi-3.5 Mini (~2.2GB)</option>
                  <option value="gemma2:2b">Gemma 2 2B (~1.6GB)</option>
                </select>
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
