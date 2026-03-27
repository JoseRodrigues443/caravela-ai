import React, { useState, useEffect } from 'react';
import { apiClient, Service } from '../api/client';
import { EditServiceModal } from './EditServiceModal';
import { ConfirmationDialog } from './ConfirmationDialog';
import { IntegrationSettingsModal } from './IntegrationSettings';
import { IntegrationActionsModal } from './IntegrationActionsModal';
import { icons } from '../icons';

interface IntegrationsListProps {
  onAddIntegration: () => void;
  refreshTrigger?: number; // Used to trigger a refresh when a new integration is added
}

export const IntegrationsList: React.FC<IntegrationsListProps> = ({ onAddIntegration, refreshTrigger }) => {
  const [services, setServices] = useState<Service[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [editingService, setEditingService] = useState<Service | null>(null);
  const [deletingService, setDeletingService] = useState<Service | null>(null);
  const [settingsService, setSettingsService] = useState<Service | null>(null);
  const [actionsService, setActionsService] = useState<Service | null>(null);
  const [actionLoading, setActionLoading] = useState(false);

  const fetchServices = async () => {
    try {
      setLoading(true);
      const response = await apiClient.getServices();
      setServices(response.services);
    } catch (err) {
      console.error('Failed to fetch services:', err);
      setError('Failed to load integrations');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchServices();
  }, []);

  // Refresh when refreshTrigger changes
  useEffect(() => {
    if (refreshTrigger !== undefined) {
      fetchServices();
    }
  }, [refreshTrigger]);


  const handleEditService = (service: Service) => {
    setEditingService(service);
  };

  const handleDeleteService = (service: Service) => {
    setDeletingService(service);
  };

  const handleSettingsService = (service: Service) => {
    setSettingsService(service);
  };

  const handleActionsService = (service: Service) => {
    setActionsService(service);
  };

  const handleEditSuccess = (updatedService: Service) => {
    // Update the services list immediately
    setServices(services.map(service => 
      service.id === updatedService.id ? updatedService : service
    ));
    // Clear any previous errors
    setError(null);
    // Close the modal
    setEditingService(null);
  };

  const handleDeleteConfirm = async () => {
    if (!deletingService) return;

    try {
      setActionLoading(true);
      await apiClient.deleteService(deletingService.id);
      // Update the services list immediately
      setServices(services.filter(service => service.id !== deletingService.id));
      // Close the modal
      setDeletingService(null);
    } catch (err) {
      console.error('Failed to delete service:', err);
      setError('Failed to delete integration. Please try again.');
    } finally {
      setActionLoading(false);
    }
  };

  const handleDeleteCancel = () => {
    setDeletingService(null);
  };

  const getIntegrationIcon = (type: string) => {
    const iconKey = type as keyof typeof icons;
    const icon = icons[iconKey];
    
    if (!icon) {
      // Default icon for unknown types
      return (
        <svg className="w-5 h-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13.828 10.172a4 4 0 00-5.656 0l-4 4a4 4 0 105.656 5.656l1.102-1.101m-.758-4.899a4 4 0 005.656 0l4-4a4 4 0 00-5.656-5.656l-1.1 1.1" />
        </svg>
      );
    }
    
    return (
      <svg className="w-5 h-5 text-white" fill="currentColor" viewBox={icon.viewBox}>
        <path d={icon.path} />
      </svg>
    );
  };

  const getIntegrationColor = (type: string) => {
    switch (type) {
      case 'github':
        return 'bg-caravela-blue';
      case 'gitlab':
        return 'bg-caravela-blue-light';
      case 'slack':
        return 'bg-caravela-blue-light';
      case 'jira':
        return 'bg-caravela-teal';
      case 'zapier':
        return 'bg-caravela-teal';
      case 'n8n':
        return 'bg-caravela-teal';
      case 'mcp':
        return 'bg-caravela-teal';
      case 'gmail':
        return 'bg-red-500';
      default:
        return 'bg-gray-500';
    }
  };

  const getActiveStatusBadge = () => {
    return (
      <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-caravela-teal/20 text-caravela-teal">
        Active
      </span>
    );
  };

  const getInactiveStatusBadge = () => {
    return (
      <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-yellow-500/20 text-yellow-600 dark:text-yellow-500">
        Inactive
      </span>
    );
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center py-8">
        <div className="text-sm text-muted-foreground">Loading integrations...</div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="p-4 bg-red-500/10 border border-red-500/20 rounded-lg">
        <p className="text-sm text-red-500">{error}</p>
      </div>
    );
  }

  return (
    <div className="space-y-3">
      {services.length === 0 ? (
        <div className="text-center py-8">
          <div className="text-sm text-muted-foreground mb-4">No integrations connected</div>
          <button
            onClick={onAddIntegration}
            className="px-4 py-2 text-sm font-medium text-caravela-teal border border-caravela-teal rounded-lg hover:bg-caravela-teal/10 transition-colors"
          >
            Add your first integration
          </button>
        </div>
      ) : (
        services.map((service) => (
          <div key={service.id} className="flex items-center justify-between p-3 glass rounded-lg card-hover group">
            <div className="flex items-center space-x-3">
              <div className={`w-8 h-8 ${getIntegrationColor(service.type)} rounded-lg flex items-center justify-center`}>
                {getIntegrationIcon(service.type)}
              </div>
              <div>
                <div className="text-sm font-medium text-foreground">{service.name}</div>
                <div className="text-xs text-muted-foreground capitalize">{service.type}</div>
              </div>
            </div>
            <div className="flex items-center space-x-2">
              {service.active ? getActiveStatusBadge() : getInactiveStatusBadge()}
              <div className="flex items-center space-x-1 opacity-0 group-hover:opacity-100 transition-opacity">
                <button
                  onClick={() => handleActionsService(service)}
                  className="p-1 text-muted-foreground hover:text-caravela-teal transition-colors"
                  title="Run integration actions"
                >
                  <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden>
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13 10V3L4 14h7v7l9-11h-7z" />
                  </svg>
                </button>
                <button
                  onClick={() => handleSettingsService(service)}
                  className="p-1 text-muted-foreground hover:text-caravela-blue transition-colors"
                  title="Integration settings"
                >
                  <svg viewBox={icons.Settings.viewBox} fill="currentColor" className="w-4 h-4">
                    <path d={icons.Settings.path} />
                  </svg>
                </button>
                <button
                  onClick={() => handleEditService(service)}
                  className="p-1 text-muted-foreground hover:text-caravela-teal transition-colors"
                  title="Edit integration"
                >
                  <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                  </svg>
                </button>
                <button
                  onClick={() => handleDeleteService(service)}
                  className="p-1 text-muted-foreground hover:text-red-500 transition-colors"
                  title="Delete integration"
                >
                  <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                  </svg>
                </button>
              </div>
            </div>
          </div>
        ))
      )}

      {/* Edit Service Modal */}
      {editingService && (
        <EditServiceModal
          service={editingService}
          onClose={() => setEditingService(null)}
          onSuccess={handleEditSuccess}
        />
      )}

      {/* Delete Confirmation Dialog */}
      <ConfirmationDialog
        isOpen={deletingService !== null}
        title="Delete Integration"
        message={`Are you sure you want to delete "${deletingService?.name}"? This action cannot be undone.`}
        confirmText={actionLoading ? "Deleting..." : "Delete"}
        cancelText="Cancel"
        onConfirm={handleDeleteConfirm}
        onCancel={handleDeleteCancel}
        variant="danger"
      />

      {/* Integration Settings Modal */}
      {settingsService && (
        <IntegrationSettingsModal
          service={settingsService}
          onClose={() => setSettingsService(null)}
        />
      )}

      {actionsService && (
        <IntegrationActionsModal
          service={actionsService}
          onClose={() => setActionsService(null)}
        />
      )}
    </div>
  );
};
