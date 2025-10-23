import React, { useState, useEffect } from 'react';
import { apiClient, IntegrationSchema, ServiceRegistrationRequest } from '../api/client';

interface IntegrationFormProps {
  schema: IntegrationSchema;
  onSuccess: (service: any) => void;
  onCancel: () => void;
}

export const IntegrationForm: React.FC<IntegrationFormProps> = ({ schema, onSuccess, onCancel }) => {
  const [formData, setFormData] = useState<Record<string, any>>({});
  const [credentials, setCredentials] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});

  // Initialize form with default values
  useEffect(() => {
    const initialData: Record<string, any> = {};
    const initialCredentials: Record<string, string> = {};

    schema.fields.forEach(field => {
      if (field.default !== undefined) {
        initialData[field.name] = field.default;
      }
    });

    setFormData(initialData);
    setCredentials(initialCredentials);
  }, [schema]);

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
    const newCredentials = { ...credentials, [name]: value };
    setCredentials(newCredentials);

    // Validate credential
    const error = validateField(name, value, credential.validation);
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
      // Validate all required fields
      const newErrors: Record<string, string> = {};
      
      schema.fields.forEach(field => {
        if (field.required && (!formData[field.name] || formData[field.name] === '')) {
          newErrors[field.name] = `${field.label} is required`;
        }
      });

      schema.credentials.forEach(credential => {
        if (credential.required && (!credentials[credential.name] || credentials[credential.name] === '')) {
          newErrors[credential.name] = `${credential.label} is required`;
        }
      });

      if (Object.keys(newErrors).length > 0) {
        setErrors(newErrors);
        setLoading(false);
        return;
      }

      const serviceData: ServiceRegistrationRequest = {
        type: schema.type,
        name: formData.name || `${schema.name} Integration`,
        description: formData.description || `Integration with ${schema.name}`,
        endpoint: formData.endpoint || '',
        active: true,
        configuration: formData,
        credentials: credentials,
      };

      const service = await apiClient.registerService(serviceData);
      onSuccess(service);
    } catch (error) {
      console.error('Failed to register service:', error);
      setErrors({ submit: 'Failed to register integration. Please try again.' });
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

    return (
      <div key={credential.name} className="space-y-1">
        <label className="text-sm font-medium text-foreground">
          {credential.label}
          {credential.required && <span className="text-red-500 ml-1">*</span>}
        </label>
        <input
          type="password"
          value={value}
          onChange={(e) => handleCredentialChange(credential.name, e.target.value, credential)}
          placeholder={credential.placeholder}
          className={`w-full px-3 py-2 bg-background border rounded-lg text-sm ${
            error ? 'border-red-500' : 'border-border'
          } focus:outline-none focus:ring-2 focus:ring-caravela-teal/50`}
        />
        {credential.description && (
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
          <h2 className="text-lg font-semibold text-foreground">Add {schema.name} Integration</h2>
          <button
            onClick={onCancel}
            className="text-muted-foreground hover:text-foreground"
          >
            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <p className="text-sm text-muted-foreground mb-6">{schema.description}</p>

        <form onSubmit={handleSubmit} className="space-y-4">
          {/* Basic Information */}
          <div className="space-y-4">
            <h3 className="text-sm font-medium text-foreground">Basic Information</h3>
            
            <div className="space-y-1">
              <label htmlFor="integration-name" className="text-sm font-medium text-foreground">
                Integration Name
              </label>
              <input
                id="integration-name"
                type="text"
                value={formData.name || ''}
                onChange={(e) => handleFieldChange('name', e.target.value, {})}
                placeholder={`${schema.name} Integration`}
                className="w-full px-3 py-2 bg-background border border-border rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-caravela-teal/50"
              />
              <p className="text-xs text-muted-foreground">Optional: Custom name for this integration</p>
            </div>

            <div className="space-y-1">
              <label htmlFor="integration-description" className="text-sm font-medium text-foreground">Description</label>
              <input
                id="integration-description"
                type="text"
                value={formData.description || ''}
                onChange={(e) => handleFieldChange('description', e.target.value, {})}
                placeholder={`Integration with ${schema.name}`}
                className="w-full px-3 py-2 bg-background border border-border rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-caravela-teal/50"
              />
              <p className="text-xs text-muted-foreground">Optional: Description for this integration</p>
            </div>
          </div>

          {/* Configuration Fields */}
          {schema.fields.length > 0 && (
            <div className="space-y-4">
              <h3 className="text-sm font-medium text-foreground">Configuration</h3>
              {schema.fields.map(renderField)}
            </div>
          )}

          {/* Credential Fields */}
          {schema.credentials.length > 0 && (
            <div className="space-y-4">
              <h3 className="text-sm font-medium text-foreground">Credentials</h3>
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
              onClick={onCancel}
              className="flex-1 px-4 py-2 text-sm font-medium text-muted-foreground border border-border rounded-lg hover:bg-muted transition-colors"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={loading}
              className="flex-1 px-4 py-2 text-sm font-medium text-white bg-caravela-teal rounded-lg hover:bg-caravela-teal/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              {loading ? 'Connecting...' : 'Connect'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
