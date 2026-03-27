import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  apiClient,
  Service,
  IntegrationAction,
  ActionResult,
  ActionParameter,
} from '../api/client';
import { icons } from '../icons';

interface IntegrationActionsModalProps {
  service: Service;
  onClose: () => void;
}

function initFormForAction(action: IntegrationAction): {
  strings: Record<string, string>;
  bools: Record<string, boolean>;
} {
  const strings: Record<string, string> = {};
  const bools: Record<string, boolean> = {};
  for (const p of action.parameters) {
    const def = p.default;
    switch (p.type) {
      case 'boolean':
        bools[p.name] = typeof def === 'boolean' ? def : false;
        break;
      case 'number':
        strings[p.name] =
          def !== undefined && def !== null ? String(def) : '';
        break;
      case 'multiselect':
        strings[p.name] = Array.isArray(def) ? def.join(', ') : '';
        break;
      case 'json':
        strings[p.name] =
          def !== undefined && def !== null
            ? typeof def === 'string'
              ? def
              : JSON.stringify(def, null, 2)
            : '';
        break;
      default:
        strings[p.name] =
          def !== undefined && def !== null ? String(def) : '';
    }
  }
  return { strings, bools };
}

function buildParamsPayload(
  action: IntegrationAction,
  strings: Record<string, string>,
  bools: Record<string, boolean>
): { ok: true; params: Record<string, unknown> } | { ok: false; message: string } {
  const params: Record<string, unknown> = {};

  for (const p of action.parameters) {
    if (p.type === 'boolean') {
      params[p.name] = bools[p.name] ?? false;
      continue;
    }

    const raw = strings[p.name] ?? '';
    const trimmed = raw.trim();

    if (p.required && trimmed === '' && p.type !== 'boolean') {
      return { ok: false, message: `${p.label || p.name} is required` };
    }

    if (!p.required && trimmed === '') {
      continue;
    }

    switch (p.type) {
      case 'number': {
        const n = parseFloat(trimmed);
        if (Number.isNaN(n)) {
          return { ok: false, message: `${p.label || p.name} must be a valid number` };
        }
        params[p.name] = n;
        break;
      }
      case 'multiselect': {
        const parts = trimmed
          .split(',')
          .map((s) => s.trim())
          .filter(Boolean);
        params[p.name] = parts;
        break;
      }
      case 'json': {
        try {
          params[p.name] = JSON.parse(trimmed) as unknown;
        } catch {
          return { ok: false, message: `${p.label || p.name}: invalid JSON` };
        }
        break;
      }
      case 'select':
      case 'text':
      case 'textarea':
      default:
        params[p.name] = trimmed;
    }
  }

  return { ok: true, params };
}

function groupActionsByCategory(actions: IntegrationAction[]): [string, IntegrationAction[]][] {
  const map = new Map<string, IntegrationAction[]>();
  for (const a of actions) {
    const key = (a.category && a.category.trim()) || 'general';
    if (!map.has(key)) map.set(key, []);
    map.get(key)!.push(a);
  }
  for (const list of map.values()) {
    list.sort((x, y) => x.name.localeCompare(y.name));
  }
  return [...map.entries()].sort(([a], [b]) => a.localeCompare(b));
}

export const IntegrationActionsModal: React.FC<IntegrationActionsModalProps> = ({
  service,
  onClose,
}) => {
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [actions, setActions] = useState<IntegrationAction[]>([]);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [strings, setStrings] = useState<Record<string, string>>({});
  const [bools, setBools] = useState<Record<string, boolean>>({});
  const [executing, setExecuting] = useState(false);
  const [validationError, setValidationError] = useState<string | null>(null);
  const [lastResult, setLastResult] = useState<ActionResult | null>(null);

  const selectedAction = useMemo(
    () => actions.find((a) => a.id === selectedId) ?? null,
    [actions, selectedId]
  );

  const loadActions = useCallback(async () => {
    try {
      setLoading(true);
      setLoadError(null);
      const res = await apiClient.getServiceActions(service.id);
      const list = res.actions || [];
      setActions(list);
      if (list.length) {
        setSelectedId(list[0].id);
      } else {
        setSelectedId(null);
      }
    } catch (e) {
      console.error(e);
      setLoadError(e instanceof Error ? e.message : 'Failed to load actions');
    } finally {
      setLoading(false);
    }
  }, [service.id]);

  useEffect(() => {
    loadActions();
  }, [loadActions]);

  useEffect(() => {
    if (!selectedId) return;
    const action = actions.find((a) => a.id === selectedId);
    if (!action) return;
    const init = initFormForAction(action);
    setStrings(init.strings);
    setBools(init.bools);
    setValidationError(null);
    setLastResult(null);
  }, [selectedId, actions]);

  const handleExecute = async () => {
    if (!selectedAction) return;
    const built = buildParamsPayload(selectedAction, strings, bools);
    if (!built.ok) {
      setValidationError(built.message);
      return;
    }
    setValidationError(null);
    try {
      setExecuting(true);
      const result = await apiClient.executeServiceAction(service.id, {
        action_id: selectedAction.id,
        params: built.params,
      });
      setLastResult(result);
    } catch (e) {
      setLastResult({
        success: false,
        error: e instanceof Error ? e.message : 'Request failed',
      });
    } finally {
      setExecuting(false);
    }
  };

  const renderParamInput = (p: ActionParameter) => {
    if (p.type === 'boolean') {
      return (
        <button
          type="button"
          onClick={() => setBools((prev) => ({ ...prev, [p.name]: !prev[p.name] }))}
          className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors ${
            bools[p.name] ? 'bg-primary' : 'bg-muted'
          }`}
        >
          <span
            className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
              bools[p.name] ? 'translate-x-6' : 'translate-x-1'
            }`}
          />
        </button>
      );
    }

    if (p.type === 'select' && p.options && p.options.length > 0) {
      return (
        <select
          value={strings[p.name] ?? ''}
          onChange={(e) =>
            setStrings((prev) => ({ ...prev, [p.name]: e.target.value }))
          }
          className="w-full px-3 py-2 border border-border rounded-lg bg-background text-sm"
        >
          {!p.required && <option value="">—</option>}
          {p.options.map((opt) => (
            <option key={opt.value} value={opt.value}>
              {opt.label}
            </option>
          ))}
        </select>
      );
    }

    if (p.type === 'textarea' || p.type === 'json') {
      return (
        <textarea
          value={strings[p.name] ?? ''}
          onChange={(e) =>
            setStrings((prev) => ({ ...prev, [p.name]: e.target.value }))
          }
          placeholder={p.placeholder}
          rows={p.type === 'json' ? 8 : 4}
          className="w-full px-3 py-2 border border-border rounded-lg bg-background text-sm font-mono"
        />
      );
    }

    return (
      <input
        type={p.type === 'number' ? 'number' : 'text'}
        value={strings[p.name] ?? ''}
        onChange={(e) =>
          setStrings((prev) => ({ ...prev, [p.name]: e.target.value }))
        }
        placeholder={p.placeholder}
        className="w-full px-3 py-2 border border-border rounded-lg bg-background text-sm"
      />
    );
  };

  const grouped = useMemo(() => groupActionsByCategory(actions), [actions]);

  if (loading) {
    return (
      <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
        <div className="bg-background p-6 rounded-lg max-w-lg w-full mx-4">
          <div className="flex items-center justify-center">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary" />
            <span className="ml-3 text-muted-foreground">Loading actions...</span>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
      <div className="bg-background rounded-lg max-w-2xl w-full max-h-[90vh] overflow-hidden flex flex-col shadow-xl border border-border">
        <div className="flex items-center justify-between p-4 border-b border-border shrink-0">
          <div>
            <h2 className="text-lg font-semibold">Integration actions</h2>
            <p className="text-sm text-muted-foreground capitalize">{service.name} · {service.type}</p>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="text-muted-foreground hover:text-foreground"
            aria-label="Close"
          >
            <svg viewBox={icons.X.viewBox} fill="currentColor" className="h-5 w-5">
              <path d={icons.X.path} />
            </svg>
          </button>
        </div>

        <div className="flex-1 overflow-y-auto p-4 space-y-4">
          {loadError && (
            <div className="p-3 bg-destructive/10 border border-destructive/20 rounded-lg text-sm text-destructive">
              {loadError}
            </div>
          )}

          {!loadError && actions.length === 0 && (
            <p className="text-sm text-muted-foreground">
              This integration does not expose any actions yet.
            </p>
          )}

          {actions.length > 0 && (
            <>
              <div>
                <label className="block text-sm font-medium mb-2">Action</label>
                <select
                  value={selectedId ?? ''}
                  onChange={(e) => setSelectedId(e.target.value || null)}
                  className="w-full px-3 py-2 border border-border rounded-lg bg-background text-sm"
                >
                  {grouped.map(([category, items]) => (
                    <optgroup key={category} label={category}>
                      {items.map((a) => (
                        <option key={a.id} value={a.id}>
                          {a.name}
                        </option>
                      ))}
                    </optgroup>
                  ))}
                </select>
                {selectedAction && (
                  <p className="text-xs text-muted-foreground mt-2">{selectedAction.description}</p>
                )}
              </div>

              {selectedAction && selectedAction.parameters.length > 0 && (
                <div className="space-y-4">
                  <h3 className="text-sm font-medium">Parameters</h3>
                  {selectedAction.parameters.map((p) => (
                    <div key={p.name}>
                      <label className="block text-sm font-medium mb-1">
                        {p.label}
                        {p.required && <span className="text-destructive ml-0.5">*</span>}
                      </label>
                      {p.description && (
                        <p className="text-xs text-muted-foreground mb-1">{p.description}</p>
                      )}
                      {renderParamInput(p)}
                      {p.type === 'multiselect' && (
                        <p className="text-xs text-muted-foreground mt-1">Comma-separated values</p>
                      )}
                    </div>
                  ))}
                </div>
              )}

              {validationError && (
                <div className="p-3 bg-destructive/10 border border-destructive/20 rounded-lg text-sm text-destructive">
                  {validationError}
                </div>
              )}

              <button
                type="button"
                onClick={handleExecute}
                disabled={executing || !selectedAction}
                className="w-full py-2.5 px-4 rounded-lg bg-primary text-primary-foreground text-sm font-medium hover:opacity-90 disabled:opacity-50"
              >
                {executing ? 'Running…' : 'Run action'}
              </button>

              {lastResult && (
                <div
                  className={`rounded-lg border p-3 text-sm ${
                    lastResult.success
                      ? 'border-caravela-teal/40 bg-caravela-teal/5'
                      : 'border-destructive/30 bg-destructive/5'
                  }`}
                >
                  <div className="font-medium mb-1">
                    {lastResult.success ? 'Success' : 'Failed'}
                  </div>
                  {lastResult.message && (
                    <p className="text-foreground mb-2">{lastResult.message}</p>
                  )}
                  {lastResult.error && (
                    <p className="text-destructive mb-2">{lastResult.error}</p>
                  )}
                  {lastResult.entityUrl && (
                    <a
                      href={lastResult.entityUrl}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="text-caravela-teal underline break-all"
                    >
                      {lastResult.entityUrl}
                    </a>
                  )}
                  {lastResult.data && Object.keys(lastResult.data).length > 0 && (
                    <pre className="mt-2 text-xs overflow-x-auto p-2 rounded bg-muted/50">
                      {JSON.stringify(lastResult.data, null, 2)}
                    </pre>
                  )}
                </div>
              )}
            </>
          )}
        </div>
      </div>
    </div>
  );
};
