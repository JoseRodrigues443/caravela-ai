import { useState, useEffect } from 'react';
import { apiClient, type AIResourceStats } from '../api/client';

export type { AIResourceStats };

// Types matching the backend API
export interface Event {
  event_type: string;
  source: string;
  title: string;
  description: string;
  metadata: Record<string, any>;
  received_at?: string;
}

export interface ActionSuggestion {
  action: string;
  confidence: number;
  reasoning: string;
  priority: string;
  draft_reply?: string;
}

export interface Model {
  id: string;
  name: string;
  size: number;
  available: boolean;
  provider: string;
}

export interface AIConfig {
  mode: string;
  privacy_mode: boolean;
  local_model: string;
}

export interface ProviderHealth {
  local: string;
  cloud: string;
  enterprise: string;
}

export interface CompletionRequest {
  model: string;
  messages: Array<{
    role: string;
    content: string;
  }>;
  temperature?: number;
  max_tokens?: number;
  stream?: boolean;
  format?: string;
}

export interface CompletionResponse {
  id: string;
  model: string;
  content: string;
  usage: {
    prompt_tokens: number;
    completion_tokens: number;
    total_tokens: number;
  };
  latency: number;
}

// Hook for AI action suggestions
export function useActionSuggestions() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const suggestActions = async (event: Event): Promise<ActionSuggestion[]> => {
    try {
      setLoading(true);
      setError(null);
      
      const response = await apiClient.suggestActions(event);
      return response.suggestions || [];
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to get action suggestions';
      setError(errorMessage);
      throw new Error(errorMessage);
    } finally {
      setLoading(false);
    }
  };

  return { suggestActions, loading, error };
}

export interface AIModelsMeta {
  local_model: string;
  embedding_model: string;
  loaded_model_ids: string[];
}

// Hook for AI models management
export function useAIModels() {
  const [models, setModels] = useState<Model[]>([]);
  const [meta, setMeta] = useState<AIModelsMeta>({
    local_model: '',
    embedding_model: '',
    loaded_model_ids: [],
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadModels = async () => {
    try {
      setLoading(true);
      setError(null);
      
      const response = await apiClient.getAIModels();
      setModels(response.models || []);
      setMeta({
        local_model: response.local_model ?? '',
        embedding_model: response.embedding_model ?? '',
        loaded_model_ids: response.loaded_model_ids ?? [],
      });
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to load models';
      setError(errorMessage);
    } finally {
      setLoading(false);
    }
  };

  const pullModel = async (modelId: string): Promise<void> => {
    try {
      setLoading(true);
      setError(null);
      
      await apiClient.pullAIModel(modelId);
      // Reload models after pulling
      await loadModels();
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to pull model';
      setError(errorMessage);
      throw new Error(errorMessage);
    } finally {
      setLoading(false);
    }
  };

  const deleteModel = async (modelId: string): Promise<void> => {
    try {
      setLoading(true);
      setError(null);
      await apiClient.deleteAIModel(modelId);
      await loadModels();
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to delete model';
      setError(errorMessage);
      throw new Error(errorMessage);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadModels();
  }, []);

  return { models, meta, loading, error, loadModels, pullModel, deleteModel };
}

/** App + Ollama disk/RAM snapshot (GET /api/v1/ai/resources). */
export function useAIResources() {
  const [stats, setStats] = useState<AIResourceStats | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const refresh = async () => {
    try {
      setLoading(true);
      setError(null);
      const data = await apiClient.getAIResources();
      setStats(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load resource stats');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    refresh();
  }, []);

  return { stats, loading, error, refresh };
}

// Hook for AI configuration
export function useAIConfig() {
  const [config, setConfig] = useState<AIConfig | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const loadConfig = async () => {
    try {
      setLoading(true);
      setError(null);
      
      const aiConfig = await apiClient.getAIConfig();
      setConfig(aiConfig);
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to load AI config';
      setError(errorMessage);
    } finally {
      setLoading(false);
    }
  };

  const updateConfig = async (newConfig: AIConfig): Promise<void> => {
    try {
      setSaving(true);
      setError(null);
      
      await apiClient.updateAIConfig(newConfig);
      setConfig(newConfig);
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to update AI config';
      setError(errorMessage);
      throw new Error(errorMessage);
    } finally {
      setSaving(false);
    }
  };

  useEffect(() => {
    loadConfig();
  }, []);

  return { config, loading, error, saving, loadConfig, updateConfig };
}

// Hook for AI health monitoring
export function useAIHealth() {
  const [health, setHealth] = useState<ProviderHealth | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const checkHealth = async () => {
    try {
      setLoading(true);
      setError(null);
      
      const healthStatus = await apiClient.getAIHealth();
      setHealth(healthStatus);
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to check AI health';
      setError(errorMessage);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    checkHealth();
    // Check health every 30 seconds
    const interval = setInterval(checkHealth, 30000);
    return () => clearInterval(interval);
  }, []);

  return { health, loading, error, checkHealth };
}

// Hook for AI completion
export function useAICompletion() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const complete = async (request: CompletionRequest): Promise<CompletionResponse> => {
    try {
      setLoading(true);
      setError(null);
      
      const response = await apiClient.aiComplete(request);
      return response;
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Failed to complete request';
      setError(errorMessage);
      throw new Error(errorMessage);
    } finally {
      setLoading(false);
    }
  };

  return { complete, loading, error };
}
