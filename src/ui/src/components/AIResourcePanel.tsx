import React from 'react';
import { formatBytes } from '../lib/formatBytes';
import type { AIResourceStats } from '../api/client';
import { icons } from '../icons';

type Props = {
  stats: AIResourceStats | null;
  loading: boolean;
  error: string | null;
  onRefresh: () => void;
  /** Omit outer card and title row when wrapped by a parent (e.g. collapsible section). */
  embedded?: boolean;
};

export const AIResourcePanel: React.FC<Props> = ({ stats, loading, error, onRefresh, embedded }) => {
  const body = (
    <>
      {error && (
        <p className="text-sm text-destructive mb-3">{error}</p>
      )}

      {!stats && !error && loading && (
        <p className="text-sm text-muted-foreground">Loading resource stats…</p>
      )}

      {stats && (
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="rounded-md border border-border bg-muted/20 p-4">
            <div className="text-xs font-medium uppercase tracking-wide text-muted-foreground mb-2">
              Caravela app (this process)
            </div>
            <dl className="space-y-2 text-sm">
              <div className="flex justify-between gap-2">
                <dt className="text-muted-foreground">Heap in use</dt>
                <dd className="font-mono tabular-nums">{formatBytes(stats.app.heap_alloc_bytes)}</dd>
              </div>
              <div className="flex justify-between gap-2">
                <dt className="text-muted-foreground">Heap reserved</dt>
                <dd className="font-mono tabular-nums">{formatBytes(stats.app.heap_sys_bytes)}</dd>
              </div>
              <div className="flex justify-between gap-2">
                <dt className="text-muted-foreground">Total from OS (Go)</dt>
                <dd className="font-mono tabular-nums">{formatBytes(stats.app.sys_bytes)}</dd>
              </div>
            </dl>
          </div>

          <div className="rounded-md border border-border bg-muted/20 p-4">
            <div className="text-xs font-medium uppercase tracking-wide text-muted-foreground mb-2">
              Ollama
            </div>
            {stats.ollama.models_list_error && (
              <p className="text-xs text-amber-600 dark:text-amber-400 mb-2">
                Model list: {stats.ollama.models_list_error}
              </p>
            )}
            {stats.ollama.running_query_error && (
              <p className="text-xs text-amber-600 dark:text-amber-400 mb-2">
                Running models: {stats.ollama.running_query_error}
              </p>
            )}
            <dl className="space-y-2 text-sm">
              <div className="flex justify-between gap-2">
                <dt className="text-muted-foreground">Models on disk (total)</dt>
                <dd className="font-mono tabular-nums">
                  {formatBytes(stats.ollama.models_on_disk_bytes_total)}
                  {stats.ollama.ollama_model_count > 0 ? (
                    <span className="text-muted-foreground font-sans text-xs ml-1">
                      ({stats.ollama.ollama_model_count} installed)
                    </span>
                  ) : null}
                </dd>
              </div>
              <div className="flex justify-between gap-2">
                <dt className="text-muted-foreground">Loaded in memory (reported)</dt>
                <dd className="font-mono tabular-nums">
                  {formatBytes(stats.ollama.loaded_memory_bytes_total)}
                  {stats.ollama.loaded_models.length > 0 ? (
                    <span className="text-muted-foreground font-sans text-xs ml-1">
                      ({stats.ollama.loaded_models.length} running)
                    </span>
                  ) : (
                    <span className="text-muted-foreground font-sans text-xs ml-1">(none)</span>
                  )}
                </dd>
              </div>
            </dl>
          </div>
        </div>
      )}

      {stats && stats.ollama.loaded_models.length > 0 && (
        <div className="mt-4">
          <div className="text-xs font-medium text-muted-foreground mb-2">Currently loaded models (Ollama)</div>
          <ul className="space-y-1.5">
            {stats.ollama.loaded_models.map((m) => {
              const footprint = m.size_vram && m.size_vram > m.size ? m.size_vram : m.size;
              return (
                <li
                  key={`${m.model}-${footprint}`}
                  className="flex justify-between gap-2 text-sm font-mono border-b border-border/50 pb-1.5 last:border-0"
                >
                  <span className="truncate">{m.model || m.name}</span>
                  <span className="shrink-0 tabular-nums text-muted-foreground">
                    {formatBytes(footprint)}
                    {(m.size_vram ?? 0) > 0 ? ' (incl. VRAM)' : ''}
                  </span>
                </li>
              );
            })}
          </ul>
        </div>
      )}

      <p className="text-xs text-muted-foreground mt-4">
        Disk sizes come from Ollama&apos;s model catalog. Loaded memory is reported by Ollama&apos;s{' '}
        <code className="text-[0.7rem]">/api/ps</code> (upgrade Ollama if missing). Caravela figures are Go{' '}
        <code className="text-[0.7rem]">runtime.MemStats</code> for the API process only, not the desktop shell.
      </p>
    </>
  );

  if (embedded) {
    return <div className="space-y-4">{body}</div>;
  }

  return (
    <div className="glass rounded-lg p-6">
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center">
          <svg viewBox={icons.Activity.viewBox} fill="currentColor" className="h-6 w-6 text-primary mr-3">
            <path d={icons.Activity.path} />
          </svg>
          <div>
            <h3 className="text-lg font-semibold">Memory &amp; disk impact</h3>
            <p className="text-muted-foreground text-sm">
              Caravela backend (Go runtime) vs Ollama models on disk and loaded in RAM
            </p>
          </div>
        </div>
        <button
          type="button"
          onClick={() => void onRefresh()}
          disabled={loading}
          className="px-3 py-1 text-sm border border-border rounded-md hover:bg-muted/50 disabled:opacity-50"
        >
          {loading ? 'Refreshing…' : 'Refresh'}
        </button>
      </div>
      {body}
    </div>
  );
};
