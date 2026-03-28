import React, { useState, type ReactNode } from 'react';
import { useAIModels, useAIResources } from '../hooks/useAI';
import { useAISettings } from '../hooks/useAISettings';
import { formatBytes } from '../lib/formatBytes';
import { ollamaNameMatches, rowIsInLoadedSet, rowIsProtected } from '../lib/ollamaModelMatch';
import { AIResourcePanel } from './AIResourcePanel';
import { icons } from '../icons';

type CollapsibleSettingsSectionProps = {
  title: string;
  subtitle?: ReactNode;
  iconName: keyof typeof icons;
  defaultOpen?: boolean;
  headerRight?: ReactNode;
  children: ReactNode;
};

function CollapsibleSettingsSection({
  title,
  subtitle,
  iconName,
  defaultOpen = true,
  headerRight,
  children,
}: CollapsibleSettingsSectionProps) {
  const [open, setOpen] = useState(defaultOpen);
  const icon = icons[iconName];
  return (
    <div className="glass rounded-lg overflow-hidden">
      <div className="flex items-stretch">
        <button
          type="button"
          onClick={() => setOpen((o) => !o)}
          className="flex flex-1 items-start gap-2 min-w-0 p-6 text-left hover:bg-muted/15 transition-colors"
          aria-expanded={open}
        >
          <svg
            viewBox={icons.ChevronDown.viewBox}
            fill="currentColor"
            className={`h-5 w-5 text-muted-foreground shrink-0 mt-1 transition-transform duration-200 ${
              open ? 'rotate-180' : ''
            }`}
            aria-hidden
          >
            <path d={icons.ChevronDown.path} />
          </svg>
          <svg viewBox={icon.viewBox} fill="currentColor" className="h-6 w-6 text-primary shrink-0 mt-0.5">
            <path d={icon.path} />
          </svg>
          <div className="min-w-0 flex-1">
            <h3 className="text-lg font-semibold leading-tight">{title}</h3>
            {subtitle != null && subtitle !== '' && (
              <div className="text-muted-foreground text-sm mt-1">{subtitle}</div>
            )}
          </div>
        </button>
        {headerRight != null && (
          <div className="flex items-center gap-2 shrink-0 pr-6 py-6 self-start">{headerRight}</div>
        )}
      </div>
      {open && (
        <div className="px-6 pb-6 pt-0 border-t border-border/40 space-y-4">{children}</div>
      )}
    </div>
  );
}

export const AISettings: React.FC = () => {
  const {
    settings,
    loading,
    error,
    saving,
    toggleAllowAI,
    addToBlacklist,
    removeFromBlacklist,
    clearBlacklist,
    availableIntegrationTypes,
  } = useAISettings();
  const {
    models,
    meta: modelsMeta,
    loading: modelsLoading,
    error: modelsError,
    loadModels,
    deleteModel,
  } = useAIModels();
  const [deletingModelId, setDeletingModelId] = useState<string | null>(null);
  const {
    stats: resourceStats,
    loading: resourcesLoading,
    error: resourcesError,
    refresh: refreshResources,
  } = useAIResources();

  const [showAddIntegration, setShowAddIntegration] = useState(false);
  const [selectedIntegration, setSelectedIntegration] = useState('');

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

  if (!settings) {
    return (
      <div className="p-6 text-center text-muted-foreground">
        No AI settings found
      </div>
    );
  }

  const handleAddToBlacklist = async () => {
    if (selectedIntegration && !settings.blacklist.includes(selectedIntegration)) {
      try {
        await addToBlacklist(selectedIntegration);
        setSelectedIntegration('');
        setShowAddIntegration(false);
      } catch (err) {
        console.error('Failed to add integration to blacklist:', err);
      }
    }
  };

  const handleRemoveFromBlacklist = async (integrationType: string) => {
    try {
      await removeFromBlacklist(integrationType);
    } catch (err) {
      console.error('Failed to remove integration from blacklist:', err);
    }
  };

  const handleClearBlacklist = async () => {
    try {
      await clearBlacklist();
    } catch (err) {
      console.error('Failed to clear blacklist:', err);
    }
  };

  const availableForBlacklist = availableIntegrationTypes.filter(
    type => settings.blacklist.indexOf(type) === -1
  );

  return (
    <div className="space-y-4">
      {saving && (
        <div className="flex items-center justify-end text-muted-foreground">
          <div className="animate-spin rounded-full h-4 w-4 border-b-2 border-primary mr-2"></div>
          <span className="text-sm">Saving...</span>
        </div>
      )}

      <CollapsibleSettingsSection
        title="AI Features"
        subtitle="Enable or disable AI processing across all integrations"
        iconName="Brain"
        defaultOpen
        headerRight={
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              void toggleAllowAI();
            }}
            disabled={saving}
            className={`w-11 h-6 rounded-full relative transition-colors shrink-0 ${
              settings.allow_ai ? 'bg-caravela-teal' : 'bg-muted'
            } ${saving ? 'opacity-50 cursor-not-allowed' : ''}`}
          >
            <span
              className={`w-4 h-4 bg-white rounded-full absolute top-1 transition-all ${
                settings.allow_ai ? 'right-1' : 'left-1'
              }`}
            />
          </button>
        }
      >
        <div className="p-3 rounded-md bg-muted/50">
          <div className="flex items-center">
            <svg viewBox={icons.Info.viewBox} fill="currentColor" className="h-4 w-4 text-muted-foreground mr-2 shrink-0">
              <path d={icons.Info.path} />
            </svg>
            <span className="text-sm text-muted-foreground">
              {settings.allow_ai
                ? 'AI features are enabled. AI will process data from non-blacklisted integrations.'
                : 'AI features are disabled. No AI processing will occur.'}
            </span>
          </div>
        </div>
      </CollapsibleSettingsSection>

      <CollapsibleSettingsSection
        title="Local models installed"
        subtitle={
          <>
            <strong className="font-medium text-foreground/90">Chat</strong> and{' '}
            <strong className="font-medium text-foreground/90">Embeddings</strong> show models selected in AI
            configuration. <strong className="font-medium text-foreground/90">In RAM</strong> means Ollama has the model
            loaded right now. You can remove other models to free disk space.
          </>
        }
        iconName="Cpu"
        defaultOpen={false}
        headerRight={
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              void loadModels();
              void refreshResources();
            }}
            disabled={modelsLoading}
            className="px-3 py-1 text-sm border border-border rounded-md hover:bg-muted/50 disabled:opacity-50"
          >
            {modelsLoading ? 'Refreshing…' : 'Refresh'}
          </button>
        }
      >
        {modelsError && (
          <p className="text-sm text-destructive">{modelsError}</p>
        )}
        {!modelsError && models.filter((m) => m.provider === 'ollama').length === 0 && !modelsLoading && (
          <p className="text-sm text-muted-foreground">
            No Ollama models found. Start Ollama and pull models (e.g. <code className="text-xs">make ollama-start</code>).
          </p>
        )}
        <ul className="space-y-2">
          {models
            .filter((m) => m.provider === 'ollama')
            .map((m) => {
              const disk = typeof m.size === 'number' ? m.size : 0;
              const isChat = ollamaNameMatches(modelsMeta.local_model, m.id);
              const isEmbed = ollamaNameMatches(modelsMeta.embedding_model, m.id);
              const inRAM = rowIsInLoadedSet(m.id, modelsMeta.loaded_model_ids);
              const protectedRow = rowIsProtected(m.id, modelsMeta.local_model, modelsMeta.embedding_model);
              return (
                <li
                  key={m.id}
                  className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 p-3 rounded-md border border-border bg-muted/20"
                >
                  <div className="min-w-0 flex-1">
                    <div className="font-medium font-mono text-sm truncate">{m.id}</div>
                    <div className="flex flex-wrap gap-1.5 mt-1.5">
                      {isChat && (
                        <span className="text-[0.65rem] px-1.5 py-0.5 rounded bg-primary/15 text-primary border border-primary/30">
                          Chat
                        </span>
                      )}
                      {isEmbed && (
                        <span className="text-[0.65rem] px-1.5 py-0.5 rounded bg-accent/15 text-accent-foreground border border-border">
                          Embeddings
                        </span>
                      )}
                      {inRAM && (
                        <span className="text-[0.65rem] px-1.5 py-0.5 rounded bg-amber-500/15 text-amber-700 dark:text-amber-400 border border-amber-500/30">
                          In RAM
                        </span>
                      )}
                      {!isChat && !isEmbed && !inRAM && (
                        <span className="text-[0.65rem] text-muted-foreground">Unused by app config</span>
                      )}
                    </div>
                  </div>
                  <div className="flex items-center gap-3 shrink-0">
                    <div className="text-right">
                      <div className="text-sm font-semibold tabular-nums">
                        {disk > 0 ? formatBytes(disk) : '—'}
                      </div>
                      <div className="text-[0.65rem] uppercase tracking-wide text-muted-foreground">on disk</div>
                    </div>
                    {!protectedRow ? (
                      <button
                        type="button"
                        title="Remove model from disk"
                        disabled={modelsLoading || deletingModelId === m.id}
                        className="p-2 rounded-md border border-destructive/40 text-destructive hover:bg-destructive/10 disabled:opacity-50"
                        onClick={async () => {
                          if (
                            !window.confirm(
                              `Remove “${m.id}” from disk? This cannot be undone.`
                            )
                          ) {
                            return;
                          }
                          setDeletingModelId(m.id);
                          try {
                            await deleteModel(m.id);
                            await refreshResources();
                          } catch {
                            /* useAIModels sets error */
                          } finally {
                            setDeletingModelId(null);
                          }
                        }}
                      >
                        <svg viewBox={icons.Trash2.viewBox} fill="currentColor" className="h-4 w-4">
                          <path d={icons.Trash2.path} />
                        </svg>
                      </button>
                    ) : (
                      <span className="text-[0.65rem] text-muted-foreground w-[4.5rem] text-right">In use</span>
                    )}
                  </div>
                </li>
              );
            })}
        </ul>
      </CollapsibleSettingsSection>

      <CollapsibleSettingsSection
        title="Memory & disk impact"
        subtitle="Caravela backend (Go runtime) vs Ollama models on disk and loaded in RAM"
        iconName="Activity"
        defaultOpen={false}
        headerRight={
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              void refreshResources();
            }}
            disabled={resourcesLoading}
            className="px-3 py-1 text-sm border border-border rounded-md hover:bg-muted/50 disabled:opacity-50"
          >
            {resourcesLoading ? 'Refreshing…' : 'Refresh'}
          </button>
        }
      >
        <AIResourcePanel
          embedded
          stats={resourceStats}
          loading={resourcesLoading}
          error={resourcesError}
          onRefresh={refreshResources}
        />
      </CollapsibleSettingsSection>

      <CollapsibleSettingsSection
        title="Integration Blacklist"
        subtitle="Exclude specific integrations from AI processing"
        iconName="Shield"
        defaultOpen={false}
        headerRight={
          settings.blacklist.length > 0 ? (
            <button
              type="button"
              onClick={(e) => {
                e.stopPropagation();
                void handleClearBlacklist();
              }}
              disabled={saving}
              className="text-sm text-destructive hover:text-destructive/80 disabled:opacity-50"
            >
              Clear All
            </button>
          ) : null
        }
      >
        {/* Current Blacklist */}
        {settings.blacklist.length > 0 ? (
          <div className="space-y-2 mb-4">
            {settings.blacklist.map((integrationType) => (
              <div
                key={integrationType}
                className="flex items-center justify-between p-3 bg-destructive/10 border border-destructive/20 rounded-md"
              >
                <div className="flex items-center">
                  <svg viewBox={icons.X.viewBox} fill="currentColor" className="h-4 w-4 text-destructive mr-2">
                    <path d={icons.X.path} />
                  </svg>
                  <span className="font-medium capitalize">{integrationType}</span>
                </div>
                <button
                  onClick={() => handleRemoveFromBlacklist(integrationType)}
                  disabled={saving}
                  className="text-destructive hover:text-destructive/80 disabled:opacity-50"
                >
                  <svg viewBox={icons.Trash2.viewBox} fill="currentColor" className="h-4 w-4">
                    <path d={icons.Trash2.path} />
                  </svg>
                </button>
              </div>
            ))}
          </div>
        ) : (
          <div className="p-4 text-center text-muted-foreground bg-muted/30 rounded-md mb-4">
            <svg viewBox={icons.CheckCircle.viewBox} fill="currentColor" className="h-8 w-8 mx-auto mb-2 text-green-500">
              <path d={icons.CheckCircle.path} />
            </svg>
            <p>No integrations are blacklisted. AI will process all integrations.</p>
          </div>
        )}

        {/* Add to Blacklist */}
        {availableForBlacklist.length > 0 && (
          <div>
            {!showAddIntegration ? (
              <button
                onClick={() => setShowAddIntegration(true)}
                disabled={saving}
                className="flex items-center px-4 py-2 text-sm font-medium text-primary hover:text-primary/80 disabled:opacity-50"
              >
                <svg viewBox={icons.Plus.viewBox} fill="currentColor" className="h-4 w-4 mr-2">
                  <path d={icons.Plus.path} />
                </svg>
                Add Integration to Blacklist
              </button>
            ) : (
              <div className="flex items-center space-x-2">
                <select
                  value={selectedIntegration}
                  onChange={(e) => setSelectedIntegration(e.target.value)}
                  disabled={saving}
                  className="flex-1 px-3 py-2 border border-input rounded-md bg-background text-foreground focus:outline-none focus:ring-2 focus:ring-ring disabled:opacity-50"
                >
                  <option value="">Select an integration...</option>
                  {availableForBlacklist.map((type) => (
                    <option key={type} value={type}>
                      {type.charAt(0).toUpperCase() + type.slice(1)}
                    </option>
                  ))}
                </select>
                <button
                  onClick={handleAddToBlacklist}
                  disabled={!selectedIntegration || saving}
                  className="px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  Add
                </button>
                <button
                  onClick={() => {
                    setShowAddIntegration(false);
                    setSelectedIntegration('');
                  }}
                  disabled={saving}
                  className="px-4 py-2 border border-input rounded-md hover:bg-muted disabled:opacity-50"
                >
                  Cancel
                </button>
              </div>
            )}
          </div>
        )}
      </CollapsibleSettingsSection>

      <CollapsibleSettingsSection
        title="Last updated"
        subtitle="When these AI settings were last saved"
        iconName="Clock"
        defaultOpen={false}
      >
        <p className="text-sm text-muted-foreground">
          {new Date(settings.updated_at).toLocaleString()}
        </p>
      </CollapsibleSettingsSection>
    </div>
  );
};
