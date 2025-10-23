import React, { useState, useEffect } from 'react';
import { apiClient, Service, IntegrationSchema } from '../api/client';

interface EditServiceModalProps {
  service: Service;
  onClose: () => void;
  onSuccess: (service: Service) => void;
}

export const EditServiceModal: React.FC<EditServiceModalProps> = ({ service, onClose, onSuccess }) => {
  const [formData, setFormData] = useState<Record<string, any>>({});
  const [credentials, setCredentials] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [schema, setSchema] = useState<IntegrationSchema | null>(null);

  // Initialize form with service data
  useEffect(() => {
    const initialData: Record<string, any> = { 
      ...service.config,
      name: service.name,
      description: service.description,
      endpoint: service.endpoint,
      active: service.active
    };
    
    // Initialize credentials with __CARAVELA_SECRET__ placeholders
    const initialCredentials: Record<string, string> = {};
    if (service.credentials) {
      for (const [key, value] of Object.entries(service.credentials)) {
        initialCredentials[key] = value; // This will be __CARAVELA_SECRET__ for secret fields
      }
    }

    // Initialize form data from service config
    setFormData(initialData);
    setCredentials(initialCredentials);

    // Fetch schema for this service type
    const fetchSchema = async () => {
      try {
        const schemaData = await apiClient.getIntegrationSchema(service.type);
        setSchema(schemaData);
      } catch (err) {
        console.error('Failed to fetch schema:', err);
      }
    };

    fetchSchema();
  }, [service]);

  const validateField = (_name: string, value: any, validation?: any): string | null => {
    if (!validation) return null;

    if (validation.minLength && String(value).length < validation.minLength) {
      return validation.errorMessage || `Minimum length is ${validation.minLength}`;
    }

    if (validation.maxLength && String(value).length > validation.maxLength) {
      return validation.errorMessage || `Maximum length is ${validation.maxLength}`;
    }

    if (validation.pattern && !new RegExp(validation.pattern).test(String(value))) {
      return validation.errorMessage || 'Invalid format';
    }

    return null;
  };

  const handleFieldChange = (name: string, value: any, field: any) => {
    const newFormData = { ...formData, [name]: value };
    setFormData(newFormData);

    // Validate field
    const error = validateField(name, value, field.validation);
    if (error) {
      setErrors(prev => ({ ...prev, [name]: error }));
    } else {
      setErrors(prev => {
        const newErrors = { ...prev };
        delete newErrors[name];
        return newErrors;
      });
    }
  };

  const handleCredentialChange = (name: string, value: string, credential: any) => {
    // If the field is empty and it was previously a secret placeholder, keep it as placeholder
    const currentValue = credentials[name];
    const newValue = (value === '' && currentValue === '__CARAVELA_SECRET__') ? '__CARAVELA_SECRET__' : value;
    
    const newCredentials = { ...credentials, [name]: newValue };
    setCredentials(newCredentials);

    // Validate credential (only if it's not a secret placeholder)
    const error = newValue === '__CARAVELA_SECRET__' ? null : validateField(name, newValue, credential.validation);
    if (error) {
      setErrors(prev => ({ ...prev, [name]: error }));
    } else {
      setErrors(prev => {
        const newErrors = { ...prev };
        delete newErrors[name];
        return newErrors;
      });
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);

    try {
      // Validate all required fields if schema is available
      const newErrors: Record<string, string> = {};
      
      if (schema) {
        for (const field of schema.fields) {
          if (field.required && (!formData[field.name] || formData[field.name] === '')) {
            newErrors[field.name] = `${field.label} is required`;
          }
        }

        for (const credential of schema.credentials) {
          const credentialValue = credentials[credential.name];
          // Only validate as required if it's not a secret placeholder (which means there's already a value)
          if (credential.required && (!credentialValue || credentialValue === '') && credentialValue !== '__CARAVELA_SECRET__') {
            newErrors[credential.name] = `${credential.label} is required`;
          }
        }
      }

      if (Object.keys(newErrors).length > 0) {
        setErrors(newErrors);
        setLoading(false);
        return;
      }

      const updateData = {
        name: formData.name || service.name,
        description: formData.description || service.description,
        endpoint: formData.endpoint || service.endpoint,
        active: formData.active !== undefined ? formData.active : service.active,
        configuration: formData,
        credentials: credentials,
      };

      const updatedService = await apiClient.updateService(service.id, updateData);
      onSuccess(updatedService);
      // Note: onSuccess callback should handle closing the modal
    } catch (error) {
      console.error('Failed to update service:', error);
      setErrors({ submit: 'Failed to update integration. Please try again.' });
    } finally {
      setLoading(false);
    }
  };

  const renderField = (field: any) => {
    const value = formData[field.name] || '';
    const error = errors[field.name];

    switch (field.type) {
      case 'text':
      case 'url':
      case 'email':
        return (
          <div key={field.name} className="space-y-1">
            <label className="text-sm font-medium text-foreground">
              {field.label}
              {field.required && <span className="text-red-500 ml-1">*</span>}
            </label>
            <input
              type={field.type}
              value={value}
              onChange={(e) => handleFieldChange(field.name, e.target.value, field)}
              placeholder={field.placeholder}
              className={`w-full px-3 py-2 bg-background border rounded-lg text-sm ${
                error ? 'border-red-500' : 'border-border'
              } focus:outline-none focus:ring-2 focus:ring-caravela-teal/50`}
            />
            {field.description && (
              <p className="text-xs text-muted-foreground">{field.description}</p>
            )}
            {error && <p className="text-xs text-red-500">{error}</p>}
          </div>
        );

      case 'password':
        return (
          <div key={field.name} className="space-y-1">
            <label className="text-sm font-medium text-foreground">
              {field.label}
              {field.required && <span className="text-red-500 ml-1">*</span>}
            </label>
            <input
              type="password"
              value={value}
              onChange={(e) => handleFieldChange(field.name, e.target.value, field)}
              placeholder={field.placeholder}
              className={`w-full px-3 py-2 bg-background border rounded-lg text-sm ${
                error ? 'border-red-500' : 'border-border'
              } focus:outline-none focus:ring-2 focus:ring-caravela-teal/50`}
            />
            {field.description && (
              <p className="text-xs text-muted-foreground">{field.description}</p>
            )}
            {error && <p className="text-xs text-red-500">{error}</p>}
          </div>
        );

      case 'boolean':
        return (
          <div key={field.name} className="flex items-center space-x-2">
            <input
              type="checkbox"
              checked={value}
              onChange={(e) => handleFieldChange(field.name, e.target.checked, field)}
              className="w-4 h-4 text-caravela-teal bg-background border-border rounded focus:ring-caravela-teal/50"
            />
            <label className="text-sm font-medium text-foreground">
              {field.label}
              {field.required && <span className="text-red-500 ml-1">*</span>}
            </label>
            {field.description && (
              <p className="text-xs text-muted-foreground ml-6">{field.description}</p>
            )}
            {error && <p className="text-xs text-red-500 ml-6">{error}</p>}
          </div>
        );

      case 'select':
        return (
          <div key={field.name} className="space-y-1">
            <label className="text-sm font-medium text-foreground">
              {field.label}
              {field.required && <span className="text-red-500 ml-1">*</span>}
            </label>
            <select
              value={value}
              onChange={(e) => handleFieldChange(field.name, e.target.value, field)}
              className={`w-full px-3 py-2 bg-background border rounded-lg text-sm ${
                error ? 'border-red-500' : 'border-border'
              } focus:outline-none focus:ring-2 focus:ring-caravela-teal/50`}
            >
              <option value="">{field.placeholder || 'Select an option'}</option>
              {field.options?.map((option: any) => (
                <option key={option.value} value={option.value}>
                  {option.label}
                </option>
              ))}
            </select>
            {field.description && (
              <p className="text-xs text-muted-foreground">{field.description}</p>
            )}
            {error && <p className="text-xs text-red-500">{error}</p>}
          </div>
        );

      case 'multiselect':
        return (
          <div key={field.name} className="space-y-1">
            <label className="text-sm font-medium text-foreground">
              {field.label}
              {field.required && <span className="text-red-500 ml-1">*</span>}
            </label>
            <div className="space-y-2">
              {field.options?.map((option: any) => (
                <label key={option.value} className="flex items-center space-x-2">
                  <input
                    type="checkbox"
                    checked={Array.isArray(value) && value.includes(option.value)}
                    onChange={(e) => {
                      const currentValues = Array.isArray(value) ? value : [];
                      const newValues = e.target.checked
                        ? [...currentValues, option.value]
                        : currentValues.filter((v: string) => v !== option.value);
                      handleFieldChange(field.name, newValues, field);
                    }}
                    className="w-4 h-4 text-caravela-teal bg-background border-border rounded focus:ring-caravela-teal/50"
                  />
                  <span className="text-sm text-foreground">{option.label}</span>
                </label>
              ))}
            </div>
            {field.description && (
              <p className="text-xs text-muted-foreground">{field.description}</p>
            )}
            {error && <p className="text-xs text-red-500">{error}</p>}
          </div>
        );

      default:
        return null;
    }
  };

  const renderCredential = (credential: any) => {
    const value = credentials[credential.name] || '';
    const error = errors[credential.name];
    const isSecretPlaceholder = value === '__CARAVELA_SECRET__';

    return (
      <div key={credential.name} className="space-y-1">
        <label className="text-sm font-medium text-foreground">
          {credential.label}
          {credential.required && <span className="text-red-500 ml-1">*</span>}
        </label>
        <input
          type="password"
          value={isSecretPlaceholder ? '' : value}
          onChange={(e) => handleCredentialChange(credential.name, e.target.value, credential)}
          placeholder={isSecretPlaceholder ? 'Current credentials (click to change)' : (credential.placeholder || 'Enter new credentials (leave blank to keep current)')}
          className={`w-full px-3 py-2 bg-background border rounded-lg text-sm ${
            error ? 'border-red-500' : 'border-border'
          } focus:outline-none focus:ring-2 focus:ring-caravela-teal/50`}
        />
        {isSecretPlaceholder && (
          <p className="text-xs text-muted-foreground">Current credentials are stored securely. Leave blank to keep current values.</p>
        )}
        {credential.description && !isSecretPlaceholder && (
          <p className="text-xs text-muted-foreground">{credential.description}</p>
        )}
        {error && <p className="text-xs text-red-500">{error}</p>}
      </div>
    );
  };

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div className="bg-background border border-border rounded-lg p-6 w-full max-w-md max-h-[90vh] overflow-y-auto">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-lg font-semibold text-foreground">Edit {service.name}</h2>
          <button
            onClick={onClose}
            className="text-muted-foreground hover:text-foreground"
          >
            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <p className="text-sm text-muted-foreground mb-6">
          Update the configuration for your {service.type} integration
        </p>

        <form onSubmit={handleSubmit} className="space-y-4">
          {/* Basic Service Information */}
          <div className="space-y-4">
            <h3 className="text-sm font-medium text-foreground">Basic Information</h3>
            
            <div className="space-y-1">
              <label htmlFor="edit-name" className="text-sm font-medium text-foreground">
                Name
                <span className="text-red-500 ml-1">*</span>
              </label>
              <input
                id="edit-name"
                type="text"
                value={formData.name || service.name}
                onChange={(e) => handleFieldChange('name', e.target.value, {})}
                placeholder="Integration name"
                className="w-full px-3 py-2 bg-background border border-border rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-caravela-teal/50"
              />
            </div>

            <div className="space-y-1">
              <label htmlFor="edit-description" className="text-sm font-medium text-foreground">Description</label>
              <input
                id="edit-description"
                type="text"
                value={formData.description || service.description}
                onChange={(e) => handleFieldChange('description', e.target.value, {})}
                placeholder="Integration description"
                className="w-full px-3 py-2 bg-background border border-border rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-caravela-teal/50"
              />
            </div>

            <div className="space-y-1">
              <label htmlFor="edit-endpoint" className="text-sm font-medium text-foreground">Endpoint</label>
              <input
                id="edit-endpoint"
                type="url"
                value={formData.endpoint || service.endpoint}
                onChange={(e) => handleFieldChange('endpoint', e.target.value, {})}
                placeholder="Service endpoint URL"
                className="w-full px-3 py-2 bg-background border border-border rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-caravela-teal/50"
              />
            </div>

            <div className="flex items-center space-x-2">
              <input
                id="edit-active"
                type="checkbox"
                checked={formData.active !== undefined ? formData.active : service.active}
                onChange={(e) => handleFieldChange('active', e.target.checked, {})}
                className="w-4 h-4 text-caravela-teal bg-background border-border rounded focus:ring-caravela-teal/50"
              />
              <label htmlFor="edit-active" className="text-sm font-medium text-foreground">Active</label>
            </div>
          </div>

          {/* Configuration Fields */}
          {schema && schema.fields.length > 0 && (
            <div className="space-y-4">
              <h3 className="text-sm font-medium text-foreground">Configuration</h3>
              {schema.fields.map(renderField)}
            </div>
          )}

          {/* Credential Fields */}
          {schema && schema.credentials.length > 0 && (
            <div className="space-y-4">
              <h3 className="text-sm font-medium text-foreground">Credentials</h3>
              <p className="text-xs text-muted-foreground">
                Leave credential fields blank to keep current values
              </p>
              {schema.credentials.map(renderCredential)}
            </div>
          )}

          {errors.submit && (
            <div className="p-3 bg-red-500/10 border border-red-500/20 rounded-lg">
              <p className="text-sm text-red-500">{errors.submit}</p>
            </div>
          )}

          <div className="flex space-x-3 pt-4">
            <button
              type="button"
              onClick={onClose}
              className="flex-1 px-4 py-2 text-sm font-medium text-muted-foreground border border-border rounded-lg hover:bg-muted transition-colors"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={loading}
              className="flex-1 px-4 py-2 text-sm font-medium text-white bg-caravela-teal rounded-lg hover:bg-caravela-teal/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              {loading ? 'Updating...' : 'Update Integration'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
