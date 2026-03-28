import { useCallback, useEffect, useMemo, useState } from 'react';
import { icons } from '../icons';
import {
  apiClient,
  AgentWorkflow,
  AgentWorkflowInput,
  IntegrationPromptExample,
  Service,
  WorkflowLibraryResponse,
  WorkflowRecipe,
  WorkflowRunResult,
} from '../api/client';

function iconForIntegrationType(type: string): { viewBox: string; path: string } {
  const t = type.toLowerCase();
  if (t.includes('github')) return icons.github;
  if (t.includes('jira')) return icons.jira;
  if (t.includes('slack')) return icons.slack;
  if (t.includes('gitlab')) return icons.gitlab;
  if (t.includes('gmail')) return icons.gmail;
  if (t.includes('calendar') || t.includes('google')) return icons.calendar;
  if (t.includes('zapier')) return icons.zapier;
  if (t.includes('n8n')) return icons.n8n;
  if (t.includes('cursor')) return icons.mcp;
  if (t.includes('spotify')) return icons.mcp;
  return icons.mcp;
}

type Props = {
  onStatsRefresh?: () => void;
};

const defaultForm = (): AgentWorkflowInput => ({
  name: '',
  description: '',
  enabled: true,
  source_service_id: undefined,
  target_service_id: undefined,
  trigger: 'manual',
  run_interval: '2h',
  system_prompt: '',
  user_prompt_template:
    'Using the context and catalog in the message, output only the JSON plan.\n\n{{context}}\n\n{{catalog}}',
  allowed_service_ids: [],
});

function firstServiceIdForType(services: Service[], integrationType: string | undefined): number | undefined {
  if (!integrationType?.trim()) return undefined;
  const want = integrationType.toLowerCase();
  const hit = services.find((s) => s.type.toLowerCase() === want);
  return hit?.id;
}

export function WorkflowsPanel({ onStatsRefresh }: Props) {
  const [workflows, setWorkflows] = useState<AgentWorkflow[]>([]);
  const [services, setServices] = useState<Service[]>([]);
  const [library, setLibrary] = useState<WorkflowLibraryResponse | null>(null);
  const [promptFilter, setPromptFilter] = useState<string>('all');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [form, setForm] = useState<AgentWorkflowInput>(defaultForm);
  const [saving, setSaving] = useState(false);
  const [runningId, setRunningId] = useState<number | null>(null);
  const [runResult, setRunResult] = useState<WorkflowRunResult | null>(null);

  const load = useCallback(async () => {
    setError(null);
    try {
      const [wfRes, svcRes, libRes] = await Promise.all([
        apiClient.listWorkflows(),
        apiClient.getServices(),
        apiClient.getWorkflowLibrary().catch(() => ({ recipes: [], prompt_examples: [] })),
      ]);
      setWorkflows(wfRes.workflows ?? []);
      setServices(svcRes.services?.filter((s) => s.active) ?? []);
      setLibrary(libRes);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to load workflows');
    } finally {
      setLoading(false);
    }
  }, []);

  const filteredPromptExamples = useMemo(() => {
    if (!library?.prompt_examples?.length) return [];
    if (promptFilter === 'all') return library.prompt_examples;
    return library.prompt_examples.filter((e) => e.integration_type === promptFilter);
  }, [library, promptFilter]);

  const promptIntegrationTypes = useMemo(() => {
    if (!library?.prompt_examples?.length) return [];
    const u = new Set(library.prompt_examples.map((e) => e.integration_type));
    return Array.from(u).sort();
  }, [library]);

  const applyRecipe = (recipe: WorkflowRecipe) => {
    setEditingId(null);
    setForm({
      name: recipe.title,
      description: recipe.description,
      enabled: true,
      source_service_id: firstServiceIdForType(services, recipe.source_integration_type),
      target_service_id: firstServiceIdForType(services, recipe.target_integration_type),
      trigger: recipe.trigger,
      run_interval: recipe.run_interval || '2h',
      system_prompt: recipe.system_prompt ?? '',
      user_prompt_template: recipe.user_prompt_template,
      allowed_service_ids: [],
    });
    setModalOpen(true);
  };

  const appendUserPrompt = (snippet: string) => {
    const t = snippet.trim();
    if (!t) return;
    setForm((f) => ({
      ...f,
      user_prompt_template:
        f.user_prompt_template.trim().length > 0 ? `${f.user_prompt_template.trim()}\n\n${t}` : t,
    }));
  };

  const appendSystemPrompt = (snippet: string) => {
    const t = snippet.trim();
    if (!t) return;
    setForm((f) => ({
      ...f,
      system_prompt: f.system_prompt.trim().length > 0 ? `${f.system_prompt.trim()}\n\n${t}` : t,
    }));
  };

  const openNewWorkflowWithExample = (ex: IntegrationPromptExample) => {
    const f = defaultForm();
    f.name = `Workflow — ${ex.title}`;
    if (ex.user_prompt_snippet?.trim()) {
      const u = ex.user_prompt_snippet.trim();
      f.user_prompt_template =
        f.user_prompt_template.trim().length > 0 ? `${f.user_prompt_template.trim()}\n\n${u}` : u;
    }
    if (ex.system_prompt_snippet?.trim()) {
      f.system_prompt = ex.system_prompt_snippet.trim();
    }
    setEditingId(null);
    setForm(f);
    setModalOpen(true);
  };

  useEffect(() => {
    void load();
  }, [load]);

  const openCreate = () => {
    setEditingId(null);
    setForm(defaultForm());
    setModalOpen(true);
  };

  const openEdit = (w: AgentWorkflow) => {
    setEditingId(w.id);
    setForm({
      name: w.name,
      description: w.description,
      enabled: w.enabled,
      source_service_id: w.source_service_id ?? undefined,
      target_service_id: w.target_service_id ?? undefined,
      trigger: w.trigger,
      run_interval: w.run_interval || '2h',
      system_prompt: w.system_prompt,
      user_prompt_template: w.user_prompt_template,
      allowed_service_ids: w.allowed_service_ids ?? [],
    });
    setModalOpen(true);
  };

  const save = async () => {
    if (!form.name.trim()) return;
    setSaving(true);
    setError(null);
    try {
      if (editingId != null) {
        await apiClient.updateWorkflow(editingId, form);
      } else {
        await apiClient.createWorkflow(form);
      }
      setModalOpen(false);
      await load();
      onStatsRefresh?.();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Save failed');
    } finally {
      setSaving(false);
    }
  };

  const remove = async (id: number) => {
    if (!globalThis.confirm('Delete this workflow?')) return;
    try {
      await apiClient.deleteWorkflow(id);
      await load();
      onStatsRefresh?.();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Delete failed');
    }
  };

  const run = async (id: number) => {
    setRunningId(id);
    setRunResult(null);
    setError(null);
    try {
      const res = await apiClient.runWorkflow(id);
      setRunResult(res);
      await load();
      onStatsRefresh?.();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Run failed');
    } finally {
      setRunningId(null);
    }
  };

  const svc = (id?: number | null) => services.find((s) => s.id === id);

  return (
    <div className="p-4 h-full flex flex-col">
      <div className="text-sm font-medium text-foreground mb-1">Agent workflows</div>
      <p className="text-xs text-muted-foreground mb-3 leading-relaxed">
        Each workflow sends your prompts plus a catalog of integration actions to the AI. The model returns JSON
        with <code className="text-[11px]">actions</code>; Caravela runs those calls on your connected services
        (manual run, on a schedule, or after a sync).
      </p>

      {library && library.recipes.length > 0 && (
        <div className="mb-4 rounded-lg border border-border/80 bg-muted/20 p-3 space-y-2">
          <div className="text-xs font-medium text-foreground">Recipe templates</div>
          <p className="text-[10px] text-muted-foreground leading-relaxed">
            Pre-made workflows: name, trigger, and prompts are filled in; source/target services match your
            connections by integration type when possible.
          </p>
          <div className="grid gap-2 sm:grid-cols-2 max-h-[220px] overflow-y-auto pr-1">
            {library.recipes.map((r) => (
              <div
                key={r.id}
                className="rounded-md border border-border/60 bg-background/60 p-2.5 flex flex-col gap-1.5"
              >
                <div className="flex items-start justify-between gap-2">
                  <span className="text-xs font-medium text-foreground leading-tight">{r.title}</span>
                  <span className="text-[9px] uppercase tracking-wide text-muted-foreground shrink-0">{r.category}</span>
                </div>
                <p className="text-[10px] text-muted-foreground line-clamp-2">{r.description}</p>
                <button
                  type="button"
                  className="mt-auto text-[10px] px-2 py-1 rounded bg-caravela-teal/15 text-caravela-teal hover:bg-caravela-teal/25 text-left w-fit"
                  onClick={() => applyRecipe(r)}
                >
                  Use template
                </button>
              </div>
            ))}
          </div>
        </div>
      )}

      {library && library.prompt_examples.length > 0 && (
        <div className="mb-4 rounded-lg border border-border/80 bg-muted/20 p-3 space-y-2">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="text-xs font-medium text-foreground">Prompt ideas by integration</div>
            <select
              className="text-[10px] rounded border border-border bg-background px-2 py-1"
              value={promptFilter}
              onChange={(e) => setPromptFilter(e.target.value)}
            >
              <option value="all">All types</option>
              {promptIntegrationTypes.map((t) => (
                <option key={t} value={t}>
                  {t}
                </option>
              ))}
            </select>
          </div>
          <p className="text-[10px] text-muted-foreground leading-relaxed">
            Snippets to merge into your user or system prompt when creating or editing a workflow.
          </p>
          <ul className="space-y-2 max-h-[200px] overflow-y-auto">
            {filteredPromptExamples.map((ex) => (
              <li
                key={ex.id}
                className="text-[10px] rounded border border-border/50 bg-background/40 p-2 flex flex-col gap-1.5"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="font-medium text-foreground">{ex.title}</span>
                  <span className="text-[9px] text-muted-foreground uppercase">{ex.integration_type}</span>
                </div>
                {ex.hint && <p className="text-muted-foreground">{ex.hint}</p>}
                {(ex.user_prompt_snippet || ex.system_prompt_snippet) && (
                  <div className="flex flex-wrap gap-1">
                    <button
                      type="button"
                      className="text-[10px] px-2 py-0.5 rounded bg-caravela-teal/15 text-caravela-teal hover:bg-caravela-teal/25"
                      onClick={() => openNewWorkflowWithExample(ex)}
                    >
                      Use snippet (new workflow)
                    </button>
                    <button
                      type="button"
                      className="text-[10px] px-2 py-0.5 rounded border border-border hover:bg-muted/50"
                      onClick={() => {
                        if (ex.user_prompt_snippet) appendUserPrompt(ex.user_prompt_snippet);
                        if (ex.system_prompt_snippet) appendSystemPrompt(ex.system_prompt_snippet);
                        setModalOpen(true);
                      }}
                    >
                      Append to current draft
                    </button>
                  </div>
                )}
              </li>
            ))}
          </ul>
        </div>
      )}

      {error && (
        <div className="text-xs text-red-600 dark:text-red-400 mb-2" role="alert">
          {error}
        </div>
      )}

      <div className="flex-1 flex flex-col space-y-4 overflow-y-auto">
        {loading ? (
          <div className="text-sm text-muted-foreground">Loading…</div>
        ) : workflows.length === 0 ? (
          <p className="text-xs text-muted-foreground">
            No workflows yet. Create one to connect tools with AI-planned actions.
          </p>
        ) : (
          workflows.map((w) => {
            const a = svc(w.source_service_id);
            const b = svc(w.target_service_id);
            const icA = a ? iconForIntegrationType(a.type) : icons.mcp;
            const icB = b ? iconForIntegrationType(b.type) : icons.mcp;
            return (
              <div
                key={w.id}
                className="glass rounded-lg p-4 card-hover cursor-pointer"
                onClick={() => openEdit(w)}
                onKeyDown={(e) => e.key === 'Enter' && openEdit(w)}
                role="button"
                tabIndex={0}
              >
                <div className="flex items-start justify-between gap-2">
                  <div className="flex-1 min-w-0">
                    <div className="text-sm font-medium text-foreground mb-1 truncate">{w.name}</div>
                    <div className="text-xs text-muted-foreground line-clamp-2">{w.description || '—'}</div>
                    <div className="flex flex-wrap items-center gap-2 mt-2">
                      <span
                        className={`inline-flex items-center px-2 py-1 rounded-full text-xs font-medium ${
                          w.enabled
                            ? 'bg-caravela-teal/20 text-caravela-teal'
                            : 'bg-yellow-500/20 text-yellow-600 dark:text-yellow-500'
                        }`}
                      >
                        {w.enabled ? 'Active' : 'Paused'}
                      </span>
                      <span className="text-[10px] text-muted-foreground uppercase tracking-wide">
                        {w.trigger === 'interval' && `every ${w.run_interval}`}
                        {w.trigger === 'after_fetch' && 'after sync'}
                        {w.trigger === 'manual' && 'manual'}
                      </span>
                      {w.last_run_status && (
                        <span className="text-[10px] text-muted-foreground">
                          Last: {w.last_run_status}
                          {w.last_run_at ? ` · ${new Date(w.last_run_at).toLocaleString()}` : ''}
                        </span>
                      )}
                    </div>
                  </div>
                  <div className="flex flex-col items-end gap-2 shrink-0">
                    <div className="w-8 h-8 bg-caravela-teal/20 rounded-lg flex items-center justify-center">
                      <div className="flex items-center space-x-0.5">
                        <svg viewBox={icA.viewBox} fill="currentColor" className="w-3 h-3 text-caravela-teal">
                          <path d={icA.path} />
                        </svg>
                        <svg viewBox={icB.viewBox} fill="currentColor" className="w-3 h-3 text-caravela-teal">
                          <path d={icB.path} />
                        </svg>
                      </div>
                    </div>
                    <div className="flex gap-1" onClick={(e) => e.stopPropagation()}>
                      <button
                        type="button"
                        className="text-[10px] px-2 py-1 rounded bg-caravela-teal/20 text-caravela-teal hover:bg-caravela-teal/30"
                        disabled={!w.enabled || runningId === w.id}
                        onClick={() => run(w.id)}
                      >
                        {runningId === w.id ? 'Running…' : 'Run'}
                      </button>
                      <button
                        type="button"
                        className="text-[10px] px-2 py-1 rounded bg-muted text-muted-foreground hover:text-foreground"
                        onClick={() => remove(w.id)}
                      >
                        Delete
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            );
          })
        )}
      </div>

      <button
        type="button"
        className="w-full mt-4 p-3 border-2 border-dashed border-border rounded-lg text-muted-foreground hover:border-caravela-teal hover:text-caravela-teal transition-colors"
        onClick={openCreate}
      >
        <span className="text-sm">+ Create workflow</span>
      </button>

      {runResult && (
        <div className="mt-3 p-3 rounded-lg bg-muted/50 border border-border text-xs font-mono max-h-40 overflow-y-auto">
          <div className="flex justify-between items-center mb-1">
            <span className="text-muted-foreground">Last run</span>
            <button type="button" className="text-[10px] text-caravela-teal" onClick={() => setRunResult(null)}>
              Dismiss
            </button>
          </div>
          <pre className="whitespace-pre-wrap break-all text-[11px]">{JSON.stringify(runResult, null, 2)}</pre>
        </div>
      )}

      {modalOpen && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
          role="dialog"
          aria-modal="true"
          onClick={() => setModalOpen(false)}
        >
          <div
            className="bg-card border border-border rounded-xl max-w-lg w-full max-h-[90vh] overflow-y-auto shadow-xl p-4 space-y-3"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="text-sm font-medium">{editingId != null ? 'Edit workflow' : 'New workflow'}</div>
            <label className="block text-xs text-muted-foreground">
              Name
              <input
                className="mt-1 w-full rounded border border-border bg-background px-2 py-1.5 text-sm"
                value={form.name}
                onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
              />
            </label>
            <label className="block text-xs text-muted-foreground">
              Description
              <textarea
                className="mt-1 w-full rounded border border-border bg-background px-2 py-1.5 text-sm min-h-[56px]"
                value={form.description}
                onChange={(e) => setForm((f) => ({ ...f, description: e.target.value }))}
              />
            </label>
            <div className="grid grid-cols-2 gap-2">
              <label className="block text-xs text-muted-foreground">
                Source service (context)
                <select
                  className="mt-1 w-full rounded border border-border bg-background px-2 py-1.5 text-sm"
                  value={form.source_service_id ?? ''}
                  onChange={(e) =>
                    setForm((f) => ({
                      ...f,
                      source_service_id: e.target.value ? Number(e.target.value) : undefined,
                    }))
                  }
                >
                  <option value="">—</option>
                  {services.map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.name} ({s.type})
                    </option>
                  ))}
                </select>
              </label>
              <label className="block text-xs text-muted-foreground">
                Target service (hint)
                <select
                  className="mt-1 w-full rounded border border-border bg-background px-2 py-1.5 text-sm"
                  value={form.target_service_id ?? ''}
                  onChange={(e) =>
                    setForm((f) => ({
                      ...f,
                      target_service_id: e.target.value ? Number(e.target.value) : undefined,
                    }))
                  }
                >
                  <option value="">—</option>
                  {services.map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.name} ({s.type})
                    </option>
                  ))}
                </select>
              </label>
            </div>
            <label className="block text-xs text-muted-foreground">
              Trigger
              <select
                className="mt-1 w-full rounded border border-border bg-background px-2 py-1.5 text-sm"
                value={form.trigger}
                onChange={(e) =>
                  setForm((f) => ({
                    ...f,
                    trigger: e.target.value as AgentWorkflowInput['trigger'],
                  }))
                }
              >
                <option value="manual">Manual (Run button / API)</option>
                <option value="interval">Interval (background)</option>
                <option value="after_fetch">After integration sync</option>
              </select>
            </label>
            {(form.trigger === 'interval' || form.trigger === 'after_fetch') && (
              <label className="block text-xs text-muted-foreground">
                {form.trigger === 'interval' ? 'Run every' : 'Min interval between runs'}
                <input
                  className="mt-1 w-full rounded border border-border bg-background px-2 py-1.5 text-sm"
                  value={form.run_interval}
                  onChange={(e) => setForm((f) => ({ ...f, run_interval: e.target.value }))}
                  placeholder="2h"
                />
              </label>
            )}
            <label className="flex items-center gap-2 text-xs">
              <input
                type="checkbox"
                checked={form.enabled}
                onChange={(e) => setForm((f) => ({ ...f, enabled: e.target.checked }))}
              />
              Enabled
            </label>
            {library && library.prompt_examples.length > 0 && (
              <label className="block text-[10px] text-muted-foreground">
                Insert library snippet
                <select
                  className="mt-1 w-full rounded border border-border bg-background px-2 py-1.5 text-[11px]"
                  defaultValue=""
                  onChange={(e) => {
                    const id = e.target.value;
                    e.target.value = '';
                    if (!id || !library) return;
                    const ex = library.prompt_examples.find((x) => x.id === id);
                    if (!ex) return;
                    if (ex.user_prompt_snippet) appendUserPrompt(ex.user_prompt_snippet);
                    if (ex.system_prompt_snippet) appendSystemPrompt(ex.system_prompt_snippet);
                  }}
                >
                  <option value="">Choose example…</option>
                  {library.prompt_examples.map((ex) => (
                    <option key={ex.id} value={ex.id}>
                      [{ex.integration_type}] {ex.title}
                    </option>
                  ))}
                </select>
              </label>
            )}
            <label className="block text-xs text-muted-foreground">
              System prompt (optional — default applies if empty)
              <textarea
                className="mt-1 w-full rounded border border-border bg-background px-2 py-1.5 text-sm font-mono text-[11px] min-h-[72px]"
                value={form.system_prompt}
                onChange={(e) => setForm((f) => ({ ...f, system_prompt: e.target.value }))}
                placeholder="Leave empty for built-in JSON-only agent instructions"
              />
            </label>
            <label className="block text-xs text-muted-foreground">
              User prompt template — use {'{{context}}'} and {'{{catalog}}'}
              <textarea
                className="mt-1 w-full rounded border border-border bg-background px-2 py-1.5 text-sm font-mono text-[11px] min-h-[80px]"
                value={form.user_prompt_template}
                onChange={(e) => setForm((f) => ({ ...f, user_prompt_template: e.target.value }))}
              />
            </label>
            <p className="text-[10px] text-muted-foreground leading-relaxed">
              Allowed services: leave integrations as-is to allow every active service, or extend the API later with
              a multi-select. The server currently allows all active services when the list is empty.
            </p>
            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                className="px-3 py-1.5 text-sm rounded border border-border"
                onClick={() => setModalOpen(false)}
              >
                Cancel
              </button>
              <button
                type="button"
                className="px-3 py-1.5 text-sm rounded bg-caravela-teal text-white disabled:opacity-50"
                disabled={saving || !form.name.trim()}
                onClick={() => void save()}
              >
                {saving ? 'Saving…' : 'Save'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
