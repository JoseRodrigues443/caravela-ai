import React, { useState, useEffect } from 'react';
import { apiClient, IntegrationSchema } from '../api/client';
import { IntegrationForm } from './IntegrationForm';
import { icons } from '../icons';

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
