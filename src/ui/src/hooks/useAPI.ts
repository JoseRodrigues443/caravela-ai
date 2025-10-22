import { useState, useEffect, useCallback } from 'react';
import { apiClient } from '../api/client';
import type {
  GenericIssue,
  GenericPullRequest,
  GenericWorkItem,
  GenericNotification,
  GenericMessage,
  GenericChannel,
  Stats,
  PaginatedResponse,
} from '../api/client';

interface UseAPIOptions {
  limit?: number;
  offset?: number;
  autoFetch?: boolean;
}

interface UseAPIState<T> {
  data: T | null;
  loading: boolean;
  error: string | null;
}

function useAPI<T>(
  fetcher: () => Promise<T>,
  deps: React.DependencyList = [],
  autoFetch: boolean = true
) {
  const [state, setState] = useState<UseAPIState<T>>({
    data: null,
    loading: autoFetch,
    error: null,
  });

  const fetch = useCallback(async () => {
    setState((prev) => ({ ...prev, loading: true, error: null }));
    try {
      const data = await fetcher();
      setState({ data, loading: false, error: null });
      return data;
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Unknown error';
      setState({ data: null, loading: false, error: errorMessage });
      throw error;
    }
  }, [fetcher]);

  useEffect(() => {
    if (autoFetch) {
      fetch();
    }
  }, [autoFetch, ...deps]);

  return {
    ...state,
    refetch: fetch,
  };
}

// Hook for fetching stats
export function useStats(autoFetch: boolean = true) {
  return useAPI<Stats>(
    () => apiClient.getStats(),
    [],
    autoFetch
  );
}

// Hook for fetching issues
export function useIssues(options: UseAPIOptions = {}) {
  const { limit = 50, offset = 0, autoFetch = true } = options;
  
  return useAPI<PaginatedResponse<GenericIssue>>(
    () => apiClient.getIssues(limit, offset),
    [limit, offset],
    autoFetch
  );
}

// Hook for fetching a single issue
export function useIssue(id: string | null, autoFetch: boolean = true) {
  return useAPI<GenericIssue>(
    () => {
      if (!id) throw new Error('Issue ID is required');
      return apiClient.getIssueById(id);
    },
    [id],
    autoFetch && !!id
  );
}

// Hook for fetching pull requests
export function usePullRequests(options: UseAPIOptions = {}) {
  const { limit = 50, offset = 0, autoFetch = true } = options;
  
  return useAPI<PaginatedResponse<GenericPullRequest>>(
    () => apiClient.getPullRequests(limit, offset),
    [limit, offset],
    autoFetch
  );
}

// Hook for fetching a single pull request
export function usePullRequest(id: string | null, autoFetch: boolean = true) {
  return useAPI<GenericPullRequest>(
    () => {
      if (!id) throw new Error('Pull Request ID is required');
      return apiClient.getPullRequestById(id);
    },
    [id],
    autoFetch && !!id
  );
}

// Hook for fetching work items
export function useWorkItems(options: UseAPIOptions = {}) {
  const { limit = 50, offset = 0, autoFetch = true } = options;
  
  return useAPI<PaginatedResponse<GenericWorkItem>>(
    () => apiClient.getWorkItems(limit, offset),
    [limit, offset],
    autoFetch
  );
}

// Hook for fetching notifications
export function useNotifications(
  options: UseAPIOptions & { unreadOnly?: boolean } = {}
) {
  const { limit = 50, offset = 0, unreadOnly = false, autoFetch = true } = options;
  
  return useAPI<PaginatedResponse<GenericNotification>>(
    () => apiClient.getNotifications(limit, offset, unreadOnly),
    [limit, offset, unreadOnly],
    autoFetch
  );
}

// Hook for fetching messages
export function useMessages(
  options: UseAPIOptions & { channelId?: string } = {}
) {
  const { limit = 50, offset = 0, channelId, autoFetch = true } = options;
  
  return useAPI<PaginatedResponse<GenericMessage>>(
    () => apiClient.getMessages(limit, offset, channelId),
    [limit, offset, channelId],
    autoFetch
  );
}

// Hook for fetching channels
export function useChannels(options: UseAPIOptions = {}) {
  const { limit = 50, offset = 0, autoFetch = true } = options;
  
  return useAPI<PaginatedResponse<GenericChannel>>(
    () => apiClient.getChannels(limit, offset),
    [limit, offset],
    autoFetch
  );
}

// Hook for health check
export function useHealthCheck(autoFetch: boolean = true) {
  return useAPI<{ status: string }>(
    () => apiClient.healthCheck(),
    [],
    autoFetch
  );
}

