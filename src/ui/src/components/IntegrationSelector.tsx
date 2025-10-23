import React, { useState, useEffect } from 'react';
import { apiClient, IntegrationSchema } from '../api/client';
import { IntegrationForm } from './IntegrationForm';

interface IntegrationSelectorProps {
  onClose: () => void;
  onSuccess: (service: any) => void;
}

export const IntegrationSelector: React.FC<IntegrationSelectorProps> = ({ onClose, onSuccess }) => {
  const [schemas, setSchemas] = useState<IntegrationSchema[]>([]);
  const [loading, setLoading] = useState(true);
  const [selectedSchema, setSelectedSchema] = useState<IntegrationSchema | null>(null);
  const [error, setError] = useState<string | null>(null);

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
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div className="bg-background border border-border rounded-lg p-6 w-full max-w-2xl max-h-[90vh] overflow-y-auto">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-semibold text-foreground">Add Integration</h2>
          <button
            onClick={onClose}
            className="text-muted-foreground hover:text-foreground"
          >
            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        {loading ? (
          <div className="flex items-center justify-center py-8">
            <div className="text-sm text-muted-foreground">Loading integrations...</div>
          </div>
        ) : error ? (
          <div className="p-4 bg-red-500/10 border border-red-500/20 rounded-lg">
            <p className="text-sm text-red-500">{error}</p>
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {schemas.map((schema) => (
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
                    <div className="flex items-center mt-2 space-x-2">
                      <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-caravela-teal/20 text-caravela-teal">
                        {schema.fields.length + schema.credentials.length} fields
                      </span>
                    </div>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
};

const getIntegrationIcon = (type: string) => {
  switch (type) {
    case 'github':
      return (
        <svg className="w-5 h-5 text-caravela-teal" fill="currentColor" viewBox="0 0 24 24">
          <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
        </svg>
      );
    case 'slack':
      return (
        <svg className="w-5 h-5 text-caravela-teal" fill="currentColor" viewBox="0 0 24 24">
          <path d="M5.042 15.165a2.528 2.528 0 0 1-2.52 2.523A2.528 2.528 0 0 1 0 15.165a2.527 2.527 0 0 1 2.522-2.52h2.52v2.52zM6.313 15.165a2.527 2.527 0 0 1 2.521-2.52 2.527 2.527 0 0 1 2.521 2.52v6.313A2.528 2.528 0 0 1 8.834 24a2.528 2.528 0 0 1-2.521-2.522v-6.313zM8.834 5.042a2.528 2.528 0 0 1-2.521-2.52A2.528 2.528 0 0 1 8.834 0a2.528 2.528 0 0 1 2.521 2.522v2.52H8.834zM8.834 6.313a2.528 2.528 0 0 1 2.521 2.521 2.528 2.528 0 0 1-2.521 2.521H2.522A2.528 2.528 0 0 1 0 8.834a2.528 2.528 0 0 1 2.522-2.521h6.312zM18.956 8.834a2.528 2.528 0 0 1 2.522-2.521A2.528 2.528 0 0 1 24 8.834a2.528 2.528 0 0 1-2.522 2.521h-2.522V8.834zM17.688 8.834a2.528 2.528 0 0 1-2.523 2.521 2.527 2.527 0 0 1-2.52-2.521V2.522A2.527 2.527 0 0 1 15.165 0a2.528 2.528 0 0 1 2.523 2.522v6.312zM15.165 18.956a2.528 2.528 0 0 1 2.523 2.522A2.528 2.528 0 0 1 15.165 24a2.527 2.527 0 0 1-2.52-2.522v-2.522h2.52zM15.165 17.688a2.527 2.527 0 0 1-2.52-2.523 2.526 2.526 0 0 1 2.52-2.52h6.313A2.527 2.527 0 0 1 24 15.165a2.528 2.528 0 0 1-2.522 2.523h-6.313z"/>
        </svg>
      );
    case 'jira':
      return (
        <svg className="w-5 h-5 text-caravela-teal" fill="currentColor" viewBox="0 0 24 24">
          <path d="M11.571 11.513H0a5.218 5.218 0 0 0 5.232 5.215h2.13v2.057A3.072 3.072 0 0 0 10.405 21.7a3.073 3.073 0 0 0 3.074-3.073v-2.057h2.13a5.218 5.218 0 0 0 5.232-5.215 5.219 5.219 0 0 0-5.232-5.216h-2.13V6.24a3.073 3.073 0 0 0-3.074-3.074 3.073 3.073 0 0 0-3.074 3.074v2.057H5.232a5.218 5.218 0 0 0-5.232 5.216z"/>
        </svg>
      );
    default:
      return (
        <svg className="w-5 h-5 text-caravela-teal" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13.828 10.172a4 4 0 00-5.656 0l-4 4a4 4 0 105.656 5.656l1.102-1.101m-.758-4.899a4 4 0 005.656 0l4-4a4 4 0 00-5.656-5.656l-1.1 1.1" />
        </svg>
      );
  }
};
