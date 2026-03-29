// API Client for Caravela AI Backend

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8765';

export interface PaginatedResponse<T> {
  data: T[];
  limit: number;
  offset: number;
  count: number;
  /** Present on dev dataset endpoint: total rows matching filters (for pagination). */
  total?: number;
}

/** GET /api/v1/ai/resources — Ollama running model row */
export interface OllamaRunningModelRow {
  name: string;
  model: string;
  size: number;
  size_vram?: number;
}

/** GET /api/v1/ai/resources */
export interface AIResourceStats {
  app: {
    heap_alloc_bytes: number;
    heap_sys_bytes: number;
    sys_bytes: number;
  };
  ollama: {
    models_list_error?: string;
    models_on_disk_bytes_total: number;
    ollama_model_count: number;
    running_query_error?: string;
    loaded_memory_bytes_total: number;
    loaded_models: OllamaRunningModelRow[];
  };
}

export interface GenericUser {
  id: string;
  username: string;
  email?: string;
  displayName?: string;
  avatarUrl?: string;
  status?: string;
  metadata?: Record<string, string>;
}

export interface CommentLocation {
  filePath?: string;
  startLine?: number;
  endLine?: number;
  startColumn?: number;
  endColumn?: number;
}

export interface GenericComment {
  id: string;
  content: string;
  author?: GenericUser;
  createdAt: string;
  updatedAt?: string;
  url?: string;
  location?: CommentLocation;
  metadata?: Record<string, string>;
}

export interface GenericIssue {
  id: string;
  title: string;
  description: string;
  status: string;
  priority?: string;
  author?: GenericUser;
  assignees?: GenericUser[];
  labels?: string[];
  createdAt: string;
  updatedAt?: string;
  url?: string;
  comments?: GenericComment[];
  source: string;
  metadata?: Record<string, string>;
}

export interface GenericPullRequest {
  id: string;
  title: string;
  description: string;
  status: string;
  author?: GenericUser;
  reviewers?: GenericUser[];
  labels?: string[];
  createdAt: string;
  updatedAt?: string;
  url?: string;
  comments?: GenericComment[];
  source: string;
  sourceBranch: string;
  targetBranch: string;
  mergeStatus?: string;
  pipelineState?: string;
  metadata?: Record<string, string>;
}

export interface GenericWorkItem {
  id: string;
  type: string;
  title: string;
  description: string;
  status: string;
  priority?: string;
  author?: GenericUser;
  assignees?: GenericUser[];
  labels?: string[];
  createdAt: string;
  updatedAt?: string;
  dueDate?: string;
  url?: string;
  comments?: GenericComment[];
  source: string;
  parentId?: string;
  metadata?: Record<string, string>;
}

export interface GenericNotification {
  id: string;
  type: string;
  title?: string;
  content: string;
  createdAt: string;
  url?: string;
  isRead: boolean;
  source: string;
  metadata?: Record<string, string>;
}

export interface Attachment {
  id: string;
  type: string;
  title?: string;
  url: string;
  mimeType?: string;
  size?: number;
}

export interface Reaction {
  emoji: string;
  count: number;
  userIds?: string[];
  createdAt?: string;
}

export interface GenericMessage {
  id: string;
  content: string;
  author?: GenericUser;
  createdAt: string;
  updatedAt?: string;
  channel?: string;
  threadId?: string;
  /** Integration origin (e.g. slack); internal/demo data uses "caravela" */
  source?: string;
  /** e.g. message, email; internal/demo uses "system" */
  type?: string;
  attachments?: Attachment[];
  reactions?: Reaction[];
  metadata?: Record<string, string>;
}

export interface GenericChannel {
  id: string;
  name: string;
  description?: string;
  isPrivate: boolean;
  members?: GenericUser[];
  createdAt: string;
  updatedAt?: string;
  source: string;
  metadata?: Record<string, string>;
}

export interface Stats {
  issues: number;
  pull_requests: number;
  work_items: number;
  notifications: number;
  unread_notifications: number;
  messages: number;
  channels: number;
  users: number;
  /** Registered services with active=true */
  active_integrations: number;
  /** Integration settings with enabled sync (scheduled automation jobs) */
  active_workflows: number;
}

/** Persisted RAG-backed insight (matches GET /api/v1/ai/suggestions). */
export interface AIInsightCard {
  id: string;
  title: string;
  summary: string;
  severity?: string;
  category?: string;
  evidence_chunk_ids?: number[];
  entity_refs?: { table: string; id: string }[];
  /** Resolved PR/MR/issue links (server-side, not stored). */
  related_links?: { label: string; url?: string; kind?: string }[];
  state: string;
  tags?: string[];
  pinned_until?: string | null;
  dedup_key?: string;
  created_at: string;
  updated_at: string;
}

export interface AISuggestion {
  suggestion: string;
  timestamp: string;
  /** Present when RAG has generated insight cards (same shape as v1 API). */
  insights?: AIInsightCard[];
  events_analyzed?: number;
  error?: string;
}

/** POST /api/v1/ai/rag/chat */
export interface RAGChatResponse {
  answer: string;
  evidence_chunk_ids?: number[];
}

export interface AISettings {
  id: number;
  allow_ai: boolean;
  blacklist: string[];
  created_at: string;
  updated_at: string;
}

export interface AISettingsUpdateRequest {
  allow_ai?: boolean;
  blacklist?: string[];
}

// Integration types
export interface IntegrationField {
  name: string;
  label: string;
  type: string;
  required: boolean;
  description?: string;
  placeholder?: string;
  default?: any;
  options?: FieldOption[];
  validation?: FieldValidation;
}

export interface IntegrationCredential {
  name: string;
  label: string;
  type: string;
  required: boolean;
  description?: string;
  placeholder?: string;
  validation?: FieldValidation;
}

export interface ActionParameter {
  name: string;
  label: string;
  type: string;
  required: boolean;
  description?: string;
  placeholder?: string;
  default?: unknown;
  options?: FieldOption[];
  validation?: FieldValidation;
}

export interface IntegrationAction {
  id: string;
  name: string;
  description: string;
  category: string;
  entityTypes: string[];
  parameters: ActionParameter[];
}

export interface ActionResult {
  success: boolean;
  message?: string;
  data?: Record<string, unknown>;
  error?: string;
  entityId?: string;
  entityUrl?: string;
}

export interface IntegrationSchema {
  type: string;
  name: string;
  description: string;
  /** Grouping label for the integration catalog (many integrations). */
  category?: string;
  icon?: string;
  fields: IntegrationField[];
  credentials: IntegrationCredential[];
  /** Available workflow actions (from GetActions; also returned by GET /api/integrations/schemas). */
  actions?: IntegrationAction[];
}

export interface FieldOption {
  value: string;
  label: string;
}

export interface FieldValidation {
  minLength?: number;
  maxLength?: number;
  pattern?: string;
  errorMessage?: string;
}

/** Stored agent workflow — AI proposes actions; server executes allowed integration calls. */
export interface AgentWorkflow {
  id: number;
  name: string;
  description: string;
  enabled: boolean;
  source_service_id?: number | null;
  target_service_id?: number | null;
  trigger: 'manual' | 'interval' | 'after_fetch';
  run_interval: string;
  system_prompt: string;
  user_prompt_template: string;
  allowed_service_ids: number[];
  last_run_at?: string | null;
  last_run_status?: string;
  last_run_error?: string;
  created_at: string;
  updated_at: string;
}

export type AgentWorkflowInput = Omit<
  AgentWorkflow,
  'id' | 'last_run_at' | 'last_run_status' | 'last_run_error' | 'created_at' | 'updated_at'
>;

export interface WorkflowRunResult {
  workflow_id: number;
  status: string;
  reasoning?: string;
  actions: {
    service_id: number;
    action_id: string;
    params?: Record<string, unknown>;
    result?: ActionResult;
    skipped?: string;
  }[];
  error?: string;
}

/** GET /api/workflows/library */
export interface WorkflowRecipe {
  id: string;
  title: string;
  description: string;
  category: string;
  trigger: 'manual' | 'interval' | 'after_fetch';
  run_interval: string;
  source_integration_type?: string;
  target_integration_type?: string;
  system_prompt?: string;
  user_prompt_template: string;
}

export interface IntegrationPromptExample {
  id: string;
  integration_type: string;
  title: string;
  hint: string;
  system_prompt_snippet?: string;
  user_prompt_snippet?: string;
}

export interface WorkflowLibraryResponse {
  recipes: WorkflowRecipe[];
  prompt_examples: IntegrationPromptExample[];
}

export interface Service {
  id: number;
  type: string;
  name: string;
  description: string;
  endpoint: string;
  active: boolean;
  config: any;
  credentials?: Record<string, string>; // Optional credentials with __CARAVELA_SECRET__ placeholders
  created_at: string;
  updated_at: string;
}

export interface ServiceRegistrationRequest {
  type: string;
  name: string;
  description: string;
  endpoint: string;
  active: boolean;
  configuration: Record<string, any>;
  credentials: Record<string, string>;
}

// Integration Settings Interfaces
export interface IntegrationSettings {
  id: number;
  service_id: number;
  fetch_interval: string;
  enabled: boolean;
  custom_settings: Record<string, any>;
  last_fetch_time?: string;
  last_fetch_status: string;
  last_fetch_error?: string;
  created_at: string;
  updated_at: string;
}

export interface IntegrationSettingsCreateRequest {
  fetch_interval: string;
  enabled: boolean;
  custom_settings?: Record<string, any>;
}

export interface IntegrationSettingsUpdateRequest {
  fetch_interval?: string;
  enabled?: boolean;
  custom_settings?: Record<string, any>;
}

export interface FetchIntervalOption {
  value: string;
  label: string;
}

export interface IntegrationSettingsField {
  name: string;
  label: string;
  type: string;
  required: boolean;
  description?: string;
  placeholder?: string;
  default?: any;
  options?: FieldOption[];
  validation?: FieldValidation;
}

export interface IntegrationSettingsSchema {
  defaultFetchInterval: string;
  fetchIntervalOptions: FetchIntervalOption[];
  customFields: IntegrationSettingsField[];
}

export interface DevLogsResponse {
  logs: string;
  truncated: boolean;
  total_bytes: number;
}

class APIClient {
  private readonly baseURL: string;

  constructor(baseURL: string = API_BASE_URL) {
    this.baseURL = baseURL;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const url = `${this.baseURL}${endpoint}`;
    
    try {
      const response = await fetch(url, {
        ...options,
        headers: {
          'Content-Type': 'application/json',
          ...options.headers,
        },
      });

      if (!response.ok) {
        const error = await response.json().catch(() => ({
          error: response.statusText,
        }));
        throw new Error(error.error || `HTTP ${response.status}`);
      }

      // Handle responses with no content (like DELETE 204)
      if (response.status === 204 || response.headers.get('content-length') === '0') {
        return undefined as T;
      }

      return await response.json();
    } catch (error) {
      if (error instanceof Error) {
        throw error;
      }
      throw new Error('Network error');
    }
  }

  // Health check
  async healthCheck(): Promise<{ status: string }> {
    return this.request('/api/health');
  }

  // Stats
  async getStats(): Promise<Stats> {
    return this.request('/api/stats');
  }

  // Issues
  async getIssues(
    limit: number = 50,
    offset: number = 0
  ): Promise<PaginatedResponse<GenericIssue>> {
    return this.request(
      `/api/issues?limit=${limit}&offset=${offset}`
    );
  }

  async getIssueById(id: string): Promise<GenericIssue> {
    return this.request(`/api/issues/${encodeURIComponent(id)}`);
  }

  // Pull Requests
  async getPullRequests(
    limit: number = 50,
    offset: number = 0
  ): Promise<PaginatedResponse<GenericPullRequest>> {
    return this.request(
      `/api/pull-requests?limit=${limit}&offset=${offset}`
    );
  }

  async getPullRequestById(id: string): Promise<GenericPullRequest> {
    return this.request(`/api/pull-requests/${encodeURIComponent(id)}`);
  }

  // Work Items
  async getWorkItems(
    limit: number = 50,
    offset: number = 0
  ): Promise<PaginatedResponse<GenericWorkItem>> {
    return this.request(
      `/api/work-items?limit=${limit}&offset=${offset}`
    );
  }

  // Notifications
  async getNotifications(
    limit: number = 50,
    offset: number = 0,
    unreadOnly: boolean = false
  ): Promise<PaginatedResponse<GenericNotification>> {
    const params = new URLSearchParams({
      limit: limit.toString(),
      offset: offset.toString(),
    });
    
    if (unreadOnly) {
      params.append('unread', 'true');
    }

    return this.request(`/api/notifications?${params}`);
  }

  async getRecentNotifications(
    limit: number = 10
  ): Promise<PaginatedResponse<GenericNotification>> {
    return this.request(`/api/notifications/recent?limit=${limit}`);
  }

  // Messages
  async getMessages(
    limit: number = 50,
    offset: number = 0,
    channelId?: string
  ): Promise<PaginatedResponse<GenericMessage>> {
    const params = new URLSearchParams({
      limit: limit.toString(),
      offset: offset.toString(),
    });
    
    if (channelId) {
      params.append('channel', channelId);
    }

    return this.request(`/api/messages?${params}`);
  }

  // Channels
  async getChannels(
    limit: number = 50,
    offset: number = 0
  ): Promise<PaginatedResponse<GenericChannel>> {
    return this.request(
      `/api/channels?limit=${limit}&offset=${offset}`
    );
  }

  // AI
  async getAISuggestions(): Promise<AISuggestion> {
    return this.request('/api/ai/suggestions');
  }

  async listAISuggestions(
    limit: number = 20,
    offset: number = 0
  ): Promise<{ data: AIInsightCard[]; count: number }> {
    const params = new URLSearchParams({
      limit: limit.toString(),
      offset: offset.toString(),
    });
    return this.request(`/api/v1/ai/suggestions?${params}`);
  }

  async patchAISuggestion(
    id: string,
    body: { state?: string; tags?: string[]; pinned_until?: string | null }
  ): Promise<{ status: string }> {
    return this.request(`/api/v1/ai/suggestions/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: JSON.stringify(body),
    });
  }

  async getAISettings(): Promise<AISettings> {
    return this.request('/api/ai/settings');
  }

  async updateAISettings(settings: AISettingsUpdateRequest): Promise<AISettings> {
    return this.request('/api/ai/settings', {
      method: 'PUT',
      body: JSON.stringify(settings),
    });
  }

  async suggestActions(event: any): Promise<{ suggestions: any[] }> {
    return this.request('/api/v1/ai/suggest-actions', {
      method: 'POST',
      body: JSON.stringify(event),
    });
  }

  async getAIModels(): Promise<{
    models: any[];
    count?: number;
    local_model?: string;
    embedding_model?: string;
    loaded_model_ids?: string[];
  }> {
    return this.request('/api/v1/ai/models');
  }

  async deleteAIModel(model: string): Promise<void> {
    await this.request('/api/v1/ai/models/delete', {
      method: 'POST',
      body: JSON.stringify({ model }),
    });
  }

  async getRecommendedPullTags(): Promise<{ tags: string[] }> {
    return this.request('/api/v1/ai/models/recommended-pulls');
  }

  async getAIResources(): Promise<AIResourceStats> {
    return this.request('/api/v1/ai/resources');
  }

  async pullAIModel(model: string): Promise<void> {
    return this.request('/api/v1/ai/models/pull', {
      method: 'POST',
      body: JSON.stringify({ model }),
    });
  }

  async getAIConfig(): Promise<any> {
    return this.request('/api/v1/ai/settings');
  }

  async updateAIConfig(config: any): Promise<any> {
    return this.request('/api/v1/ai/settings', {
      method: 'PUT',
      body: JSON.stringify(config),
    });
  }

  async getAIHealth(): Promise<any> {
    return this.request('/api/v1/ai/health');
  }

  async aiComplete(request: any): Promise<any> {
    return this.request('/api/v1/ai/complete', {
      method: 'POST',
      body: JSON.stringify(request),
    });
  }

  async ragChat(message: string): Promise<RAGChatResponse> {
    return this.request<RAGChatResponse>('/api/v1/ai/rag/chat', {
      method: 'POST',
      body: JSON.stringify({ message }),
    });
  }

  // Integration management
  async getIntegrationSchemas(): Promise<{ schemas: IntegrationSchema[]; count: number }> {
    return this.request('/api/integrations/schemas');
  }

  async getIntegrationSchema(type: string): Promise<IntegrationSchema> {
    return this.request(`/api/integrations/schemas/${encodeURIComponent(type)}`);
  }

  async getServices(): Promise<{ services: Service[]; count: number }> {
    return this.request('/api/integrations/services');
  }

  async registerService(serviceData: ServiceRegistrationRequest): Promise<Service> {
    return this.request('/api/integrations/services', {
      method: 'POST',
      body: JSON.stringify(serviceData),
    });
  }

  async updateService(id: number, serviceData: Partial<ServiceRegistrationRequest>): Promise<Service> {
    return this.request(`/api/integrations/services/${id}`, {
      method: 'PUT',
      body: JSON.stringify(serviceData),
    });
  }

  async deleteService(id: number): Promise<void> {
    return this.request(`/api/integrations/services/${id}`, {
      method: 'DELETE',
    });
  }

  async getServiceById(id: number): Promise<Service> {
    return this.request(`/api/integrations/services/${id}`);
  }

  // Integration Settings API methods
  async getIntegrationSettings(serviceId: number): Promise<IntegrationSettings> {
    return this.request(`/api/services/${serviceId}/settings`);
  }

  async createIntegrationSettings(
    serviceId: number, 
    settings: IntegrationSettingsCreateRequest
  ): Promise<IntegrationSettings> {
    return this.request(`/api/services/${serviceId}/settings`, {
      method: 'POST',
      body: JSON.stringify(settings),
    });
  }

  async updateIntegrationSettings(
    serviceId: number, 
    settings: IntegrationSettingsUpdateRequest
  ): Promise<IntegrationSettings> {
    return this.request(`/api/services/${serviceId}/settings`, {
      method: 'PUT',
      body: JSON.stringify(settings),
    });
  }

  async deleteIntegrationSettings(serviceId: number): Promise<void> {
    return this.request(`/api/services/${serviceId}/settings`, {
      method: 'DELETE',
    });
  }

  async getAllIntegrationSettings(): Promise<{ data: IntegrationSettings[]; count: number }> {
    return this.request('/api/integration-settings');
  }

  async triggerFetch(serviceId: number): Promise<{ message: string; service: string; serviceID: string }> {
    return this.request(`/api/services/${serviceId}/fetch`, {
      method: 'POST',
    });
  }

  async getServiceActions(
    serviceId: number
  ): Promise<{ actions: IntegrationAction[]; count: number }> {
    return this.request(`/api/services/${serviceId}/actions`);
  }

  async executeServiceAction(
    serviceId: number,
    body: { action_id: string; params?: Record<string, unknown> }
  ): Promise<ActionResult> {
    return this.request(`/api/services/${serviceId}/actions`, {
      method: 'POST',
      body: JSON.stringify(body),
    });
  }

  // Agent workflows (AI JSON plan → integration actions)
  async getWorkflowLibrary(): Promise<WorkflowLibraryResponse> {
    return this.request('/api/workflows/library');
  }

  async listWorkflows(): Promise<{ workflows: AgentWorkflow[] }> {
    return this.request('/api/workflows');
  }

  async createWorkflow(body: AgentWorkflowInput): Promise<AgentWorkflow> {
    return this.request('/api/workflows', {
      method: 'POST',
      body: JSON.stringify(body),
    });
  }

  async getWorkflow(id: number): Promise<AgentWorkflow> {
    return this.request(`/api/workflows/${id}`);
  }

  async updateWorkflow(id: number, body: AgentWorkflowInput): Promise<AgentWorkflow> {
    return this.request(`/api/workflows/${id}`, {
      method: 'PUT',
      body: JSON.stringify(body),
    });
  }

  async deleteWorkflow(id: number): Promise<void> {
    return this.request(`/api/workflows/${id}`, { method: 'DELETE' });
  }

  async runWorkflow(id: number): Promise<WorkflowRunResult> {
    return this.request(`/api/workflows/${id}/run`, { method: 'POST' });
  }

  // Dev Mode endpoints
  async getDevLogs(params?: {
    bytes?: number;
    lines?: number;
    max_read?: number;
  }): Promise<DevLogsResponse> {
    const qs = new URLSearchParams();
    if (params?.bytes != null) qs.set('bytes', String(params.bytes));
    if (params?.lines != null) qs.set('lines', String(params.lines));
    if (params?.max_read != null) qs.set('max_read', String(params.max_read));
    const q = qs.toString();
    return this.request(`/api/dev/logs${q ? `?${q}` : ''}`);
  }

  async deleteDevLogs(): Promise<{ message: string }> {
    return this.request('/api/dev/logs', { method: 'DELETE' });
  }

  async getDevTables(): Promise<{ tables: string[] }> {
    return this.request('/api/dev/tables');
  }

  async getDevTableData(
    table: string,
    limit: number = 50,
    offset: number = 0,
    filters?: { type?: string; source?: string; created_at_after?: string; created_at_before?: string }
  ): Promise<PaginatedResponse<any>> {
    const params = new URLSearchParams({
      limit: limit.toString(),
      offset: offset.toString(),
    });
    if (filters?.type) params.append('type', filters.type);
    if (filters?.source) params.append('source', filters.source);
    if (filters?.created_at_after) params.append('created_at_after', filters.created_at_after);
    if (filters?.created_at_before) params.append('created_at_before', filters.created_at_before);
    
    return this.request(`/api/dev/dataset/${encodeURIComponent(table)}?${params}`);
  }
}

// Export singleton instance
export const apiClient = new APIClient();

// Export class for custom instances
export default APIClient;

