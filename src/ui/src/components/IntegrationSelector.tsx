import React, { useState, useEffect, useMemo } from 'react';
import { apiClient, IntegrationSchema } from '../api/client';
import { IntegrationForm } from './IntegrationForm';
import { icons } from '../icons';

function groupSchemasByCategory(schemas: IntegrationSchema[]): [string, IntegrationSchema[]][] {
  const map = new Map<string, IntegrationSchema[]>();
  for (const s of schemas) {
    const key = (s.category && s.category.trim()) || 'Other';
    if (!map.has(key)) map.set(key, []);
    map.get(key)!.push(s);
  }
  const byName = (a: IntegrationSchema, b: IntegrationSchema) => a.name.localeCompare(b.name);
  for (const list of map.values()) list.sort(byName);
  return [...map.entries()].sort(([a], [b]) => {
    if (a === 'Other') return 1;
    if (b === 'Other') return -1;
    return a.localeCompare(b);
  });
}

function matchesIntegrationSearch(schema: IntegrationSchema, query: string): boolean {
  const words = query
    .trim()
    .toLowerCase()
    .split(/\s+/)
    .filter(Boolean);
  if (words.length === 0) return true;
  const category = (schema.category && schema.category.trim()) || 'Other';
  const haystack = [schema.name, schema.description, schema.type, category].join(' ').toLowerCase();
  return words.every((w) => haystack.includes(w));
}

interface IntegrationSelectorProps {
  onClose: () => void;
  onSuccess: (service: any) => void;
}

export const IntegrationSelector: React.FC<IntegrationSelectorProps> = ({ onClose, onSuccess }) => {
  const [schemas, setSchemas] = useState<IntegrationSchema[]>([]);
  const [loading, setLoading] = useState(true);
  const [selectedSchema, setSelectedSchema] = useState<IntegrationSchema | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [searchQuery, setSearchQuery] = useState('');

  useEffect(() => {
    const fetchSchemas = async () => {
      try {
        setLoading(true);
        const response = await apiClient.getIntegrationSchemas();
        setSchemas(response.schemas);
      } catch (err) {
        console.error('Failed to fetch integration schemas:', err);
        setError('Failed to load available integrations');
      } finally {
        setLoading(false);
      }
    };

    fetchSchemas();
  }, []);

  const groupedSchemas = useMemo(() => {
    const filtered = schemas.filter((s) => matchesIntegrationSearch(s, searchQuery));
    return groupSchemasByCategory(filtered);
  }, [schemas, searchQuery]);

  const handleSchemaSelect = (schema: IntegrationSchema) => {
    setSelectedSchema(schema);
  };

  const handleFormSuccess = (service: any) => {
    onSuccess(service);
  };

  const handleFormCancel = () => {
    setSelectedSchema(null);
  };

  if (selectedSchema) {
    return (
      <IntegrationForm
        schema={selectedSchema}
        onSuccess={handleFormSuccess}
        onCancel={handleFormCancel}
      />
    );
  }

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
      <div className="bg-background border border-border rounded-lg p-6 w-full max-w-4xl max-h-[90vh] overflow-y-auto flex flex-col">
        <div className="flex flex-col gap-4 mb-4 shrink-0">
          <div className="flex items-center justify-between gap-4">
            <h2 className="text-lg font-semibold text-foreground">Add Integration</h2>
            <button
              type="button"
              onClick={onClose}
              className="text-muted-foreground hover:text-foreground shrink-0"
              aria-label="Close"
            >
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
          <label className="relative block">
            <span className="sr-only">Search integrations</span>
            <span className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground">
              <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden>
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
                />
              </svg>
            </span>
            <input
              type="search"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Search integrations..."
              className="w-full rounded-md border border-border bg-muted/40 py-2 pl-9 pr-3 text-sm text-foreground placeholder:text-muted-foreground focus:border-caravela-teal focus:outline-none focus:ring-1 focus:ring-caravela-teal"
              autoComplete="off"
            />
          </label>
        </div>

        {loading ? (
          <div className="flex items-center justify-center py-8">
            <div className="text-sm text-muted-foreground">Loading integrations...</div>
          </div>
        ) : error ? (
          <div className="p-4 bg-red-500/10 border border-red-500/20 rounded-lg">
            <p className="text-sm text-red-500">{error}</p>
          </div>
        ) : groupedSchemas.length === 0 ? (
          <div className="py-12 text-center text-sm text-muted-foreground">
            No integrations match your search.
          </div>
        ) : (
          <div className="space-y-8 min-h-0">
            {groupedSchemas.map(([category, items]) => (
              <section key={category} aria-labelledby={`integration-category-${slugCategoryId(category)}`}>
                <h3
                  id={`integration-category-${slugCategoryId(category)}`}
                  className="text-xs font-semibold uppercase tracking-wide text-muted-foreground mb-3"
                >
                  {category}
                </h3>
                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
                  {items.map((schema) => (
                    <div
                      key={schema.type}
                      onClick={() => handleSchemaSelect(schema)}
                      className="p-4 border border-border rounded-lg hover:border-caravela-teal hover:bg-caravela-teal/5 cursor-pointer transition-all card-hover"
                    >
                      <div className="flex items-start space-x-3">
                        <div className="w-10 h-10 bg-caravela-teal/20 rounded-lg flex items-center justify-center flex-shrink-0">
                          {getIntegrationIcon(schema.type)}
                        </div>
                        <div className="flex-1 min-w-0">
                          <h3 className="text-sm font-medium text-foreground">{schema.name}</h3>
                          <p className="text-xs text-muted-foreground mt-1 line-clamp-2">
                            {schema.description}
                          </p>
                          <div className="flex items-center mt-2 flex-wrap gap-2">
                            <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-caravela-teal/20 text-caravela-teal">
                              {schema.fields.length + schema.credentials.length} fields
                            </span>
                            {schema.actions && schema.actions.length > 0 && (
                              <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-primary/15 text-primary">
                                {schema.actions.length} actions
                              </span>
                            )}
                          </div>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              </section>
            ))}
          </div>
        )}
      </div>
    </div>
  );
};

function slugCategoryId(category: string): string {
  return category.toLowerCase().replace(/\s+/g, '-').replace(/[^a-z0-9-]/g, '');
}

const getIntegrationIcon = (type: string) => {
  const iconKey = type as keyof typeof icons;
  const icon = icons[iconKey];
  
  if (!icon) {
    // Default icon for unknown types
    return (
      <svg className="w-5 h-5 text-caravela-teal" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13.828 10.172a4 4 0 00-5.656 0l-4 4a4 4 0 105.656 5.656l1.102-1.101m-.758-4.899a4 4 0 005.656 0l4-4a4 4 0 00-5.656-5.656l-1.1 1.1" />
      </svg>
    );
  }
  
  return (
    <svg className="w-5 h-5 text-caravela-teal" fill="currentColor" viewBox={icon.viewBox}>
      <path d={icon.path} />
    </svg>
  );
};
