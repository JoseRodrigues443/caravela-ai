import React, { useState } from 'react';
import { useAIModels } from '../hooks/useAI';
import { icons } from '../icons';

export const ModelManagement: React.FC = () => {
  const { models, loading, error, pullModel } = useAIModels();
  const [downloadingModel, setDownloadingModel] = useState<string | null>(null);
  const [showDownloadModal, setShowDownloadModal] = useState(false);
  const [selectedModel, setSelectedModel] = useState('');

  const handlePullModel = async (modelId: string) => {
    try {
      setDownloadingModel(modelId);
      await pullModel(modelId);
    } catch (err) {
      console.error('Failed to pull model:', err);
    } finally {
      setDownloadingModel(null);
    }
  };

  const handleDownloadSelected = async () => {
    if (!selectedModel) return;
    
    try {
      setDownloadingModel(selectedModel);
      await pullModel(selectedModel);
      setShowDownloadModal(false);
      setSelectedModel('');
    } catch (err) {
      console.error('Failed to download model:', err);
    } finally {
      setDownloadingModel(null);
    }
  };

  const formatModelSize = (size: number) => {
    if (size === 0) return 'Cloud model';
    const gb = size / (1024 * 1024 * 1024);
    return `${gb.toFixed(1)} GB`;
  };

  const getProviderIcon = (provider: string) => {
    switch (provider) {
      case 'ollama':
        return icons.Cpu;
      case 'cloud':
        return icons.Cloud;
      case 'enterprise':
        return icons.Building;
      default:
        return icons.Cpu;
    }
  };

  const getProviderColor = (provider: string) => {
    switch (provider) {
      case 'ollama':
        return 'text-blue-500';
      case 'cloud':
        return 'text-purple-500';
      case 'enterprise':
        return 'text-green-500';
      default:
        return 'text-gray-500';
    }
  };

  const recommendedModels = [
    { id: 'llama3.2:3b', name: 'Llama 3.2 3B', size: 2 * 1024 * 1024 * 1024, description: 'Fast and efficient for action suggestions' },
    { id: 'phi3.5:3.8b', name: 'Phi-3.5 Mini', size: 2.2 * 1024 * 1024 * 1024, description: 'Microsoft\'s efficient model' },
    { id: 'gemma2:2b', name: 'Gemma 2 2B', size: 1.6 * 1024 * 1024 * 1024, description: 'Google\'s lightweight model' },
  ];

  if (loading) {
    return (
      <div className="flex items-center justify-center p-8">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary"></div>
        <span className="ml-2 text-muted-foreground">Loading models...</span>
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
          <span className="text-destructive font-medium">Error loading models</span>
        </div>
        <p className="text-destructive/80 mt-2">{error}</p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center">
          <svg viewBox={icons.Cpu.viewBox} fill="currentColor" className="h-6 w-6 text-primary mr-3">
            <path d={icons.Cpu.path} />
          </svg>
          <div>
            <h2 className="text-xl font-semibold">AI Model Management</h2>
            <p className="text-muted-foreground text-sm">
              Download and manage AI models for local processing
            </p>
          </div>
        </div>
        <button
          onClick={() => setShowDownloadModal(true)}
          className="px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary/90"
        >
          Download Model
        </button>
      </div>

      {/* Available Models */}
      <div className="glass rounded-lg p-6">
        <h3 className="text-lg font-semibold mb-4">Available Models</h3>
        
        {models.length === 0 ? (
          <div className="text-center py-8 text-muted-foreground">
            <svg viewBox={icons.Cpu.viewBox} fill="currentColor" className="h-12 w-12 mx-auto mb-4 opacity-50">
              <path d={icons.Cpu.path} />
            </svg>
            <p>No models available. Download a model to get started.</p>
          </div>
        ) : (
          <div className="grid gap-4">
            {models.map((model) => {
              const providerIcon = getProviderIcon(model.provider);
              const providerColor = getProviderColor(model.provider);
              const isDownloading = downloadingModel === model.id;
              
              return (
                <div
                  key={model.id}
                  className="border border-border rounded-lg p-4 hover:bg-muted/50 transition-colors"
                >
                  <div className="flex items-center justify-between">
                    <div className="flex items-center space-x-3">
                      <svg viewBox={providerIcon.viewBox} fill="currentColor" className={`h-5 w-5 ${providerColor}`}>
                        <path d={providerIcon.path} />
                      </svg>
                      <div>
                        <div className="font-medium">{model.name}</div>
                        <div className="text-sm text-muted-foreground">
                          {formatModelSize(model.size)} • {model.provider}
                        </div>
                      </div>
                    </div>
                    
                    <div className="flex items-center space-x-3">
                      <div className={`text-sm px-2 py-1 rounded-full ${
                        model.available 
                          ? 'bg-green-100 text-green-800' 
                          : 'bg-gray-100 text-gray-800'
                      }`}>
                        {model.available ? 'Available' : 'Not Downloaded'}
                      </div>
                      
                      {!model.available && model.provider === 'ollama' && (
                        <button
                          onClick={() => handlePullModel(model.id)}
                          disabled={isDownloading}
                          className="px-3 py-1 text-sm bg-primary text-primary-foreground rounded-md hover:bg-primary/90 disabled:opacity-50"
                        >
                          {isDownloading ? (
                            <div className="flex items-center">
                              <div className="animate-spin rounded-full h-3 w-3 border-b-2 border-white mr-2"></div>
                              Downloading...
                            </div>
                          ) : (
                            'Download'
                          )}
                        </button>
                      )}
                    </div>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>

      {/* Recommended Models */}
      <div className="glass rounded-lg p-6">
        <h3 className="text-lg font-semibold mb-4">Recommended Models</h3>
        <p className="text-muted-foreground text-sm mb-4">
          These models are optimized for fast action suggestions and work well on modest hardware.
        </p>
        
        <div className="grid gap-4">
          {recommendedModels.map((model) => {
            const isDownloaded = models.some(m => m.id === model.id && m.available);
            const isDownloading = downloadingModel === model.id;
            
            return (
              <div
                key={model.id}
                className="border border-border rounded-lg p-4 hover:bg-muted/50 transition-colors"
              >
                <div className="flex items-center justify-between">
                  <div className="flex items-center space-x-3">
                    <svg viewBox={icons.Star.viewBox} fill="currentColor" className="h-5 w-5 text-yellow-500">
                      <path d={icons.Star.path} />
                    </svg>
                    <div>
                      <div className="font-medium">{model.name}</div>
                      <div className="text-sm text-muted-foreground">
                        {formatModelSize(model.size)} • {model.description}
                      </div>
                    </div>
                  </div>
                  
                  <div className="flex items-center space-x-3">
                    <div className={`text-sm px-2 py-1 rounded-full ${
                      isDownloaded 
                        ? 'bg-green-100 text-green-800' 
                        : 'bg-gray-100 text-gray-800'
                    }`}>
                      {isDownloaded ? 'Downloaded' : 'Not Downloaded'}
                    </div>
                    
                    {!isDownloaded && (
                      <button
                        onClick={() => handlePullModel(model.id)}
                        disabled={isDownloading}
                        className="px-3 py-1 text-sm bg-primary text-primary-foreground rounded-md hover:bg-primary/90 disabled:opacity-50"
                      >
                        {isDownloading ? (
                          <div className="flex items-center">
                            <div className="animate-spin rounded-full h-3 w-3 border-b-2 border-white mr-2"></div>
                            Downloading...
                          </div>
                        ) : (
                          'Download'
                        )}
                      </button>
                    )}
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      </div>

      {/* Download Modal */}
      {showDownloadModal && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <div className="bg-background border border-border rounded-lg p-6 w-full max-w-md">
            <h3 className="text-lg font-semibold mb-4">Download AI Model</h3>
            
            <div className="space-y-4">
              <div>
                <label htmlFor="model-select" className="block text-sm font-medium mb-2">Select Model</label>
                <select
                  id="model-select"
                  value={selectedModel}
                  onChange={(e) => setSelectedModel(e.target.value)}
                  className="w-full p-3 border border-border rounded-md bg-background"
                >
                  <option value="">Choose a model...</option>
                  {recommendedModels.map((model) => (
                    <option key={model.id} value={model.id}>
                      {model.name} ({formatModelSize(model.size)})
                    </option>
                  ))}
                </select>
              </div>
              
              {selectedModel && (
                <div className="p-3 bg-muted/50 rounded-md">
                  <div className="text-sm">
                    <div className="font-medium mb-1">Model Information:</div>
                    <div className="text-muted-foreground">
                      {recommendedModels.find(m => m.id === selectedModel)?.description}
                    </div>
                  </div>
                </div>
              )}
              
              <div className="flex justify-end space-x-3">
                <button
                  onClick={() => {
                    setShowDownloadModal(false);
                    setSelectedModel('');
                  }}
                  className="px-4 py-2 border border-border rounded-md hover:bg-muted/50"
                >
                  Cancel
                </button>
                <button
                  onClick={handleDownloadSelected}
                  disabled={!selectedModel || downloadingModel !== null}
                  className="px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary/90 disabled:opacity-50"
                >
                  {downloadingModel ? 'Downloading...' : 'Download'}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
