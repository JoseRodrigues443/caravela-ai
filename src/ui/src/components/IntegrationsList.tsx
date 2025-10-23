import React, { useState, useEffect } from 'react';
import { apiClient, Service } from '../api/client';
import { EditServiceModal } from './EditServiceModal';
import { ConfirmationDialog } from './ConfirmationDialog';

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
    switch (type) {
      case 'github':
        return (
          <svg className="w-5 h-5 text-white" fill="currentColor" viewBox="0 0 24 24">
            <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
          </svg>
        );
      case 'slack':
        return (
          <svg className="w-5 h-5 text-white" fill="currentColor" viewBox="0 0 24 24">
            <path d="M5.042 15.165a2.528 2.528 0 0 1-2.52 2.523A2.528 2.528 0 0 1 0 15.165a2.527 2.527 0 0 1 2.522-2.52h2.52v2.52zM6.313 15.165a2.527 2.527 0 0 1 2.521-2.52 2.527 2.527 0 0 1 2.521 2.52v6.313A2.528 2.528 0 0 1 8.834 24a2.528 2.528 0 0 1-2.521-2.522v-6.313zM8.834 5.042a2.528 2.528 0 0 1-2.521-2.52A2.528 2.528 0 0 1 8.834 0a2.528 2.528 0 0 1 2.521 2.522v2.52H8.834zM8.834 6.313a2.528 2.528 0 0 1 2.521 2.521 2.528 2.528 0 0 1-2.521 2.521H2.522A2.528 2.528 0 0 1 0 8.834a2.528 2.528 0 0 1 2.522-2.521h6.312zM18.956 8.834a2.528 2.528 0 0 1 2.522-2.521A2.528 2.528 0 0 1 24 8.834a2.528 2.528 0 0 1-2.522 2.521h-2.522V8.834zM17.688 8.834a2.528 2.528 0 0 1-2.523 2.521 2.527 2.527 0 0 1-2.52-2.521V2.522A2.527 2.527 0 0 1 15.165 0a2.528 2.528 0 0 1 2.523 2.522v6.312zM15.165 18.956a2.528 2.528 0 0 1 2.523 2.522A2.528 2.528 0 0 1 15.165 24a2.527 2.527 0 0 1-2.52-2.522v-2.522h2.52zM15.165 17.688a2.527 2.527 0 0 1-2.52-2.523 2.526 2.526 0 0 1 2.52-2.52h6.313A2.527 2.527 0 0 1 24 15.165a2.528 2.528 0 0 1-2.522 2.523h-6.313z"/>
          </svg>
        );
      case 'jira':
        return (
          <svg className="w-5 h-5 text-white" fill="currentColor" viewBox="0 0 24 24">
            <path d="M11.571 11.513H0a5.218 5.218 0 0 0 5.232 5.215h2.13v2.057A3.072 3.072 0 0 0 10.405 21.7a3.073 3.073 0 0 0 3.074-3.073v-2.057h2.13a5.218 5.218 0 0 0 5.232-5.215 5.219 5.219 0 0 0-5.232-5.216h-2.13V6.24a3.073 3.073 0 0 0-3.074-3.074 3.073 3.073 0 0 0-3.074 3.074v2.057H5.232a5.218 5.218 0 0 0-5.232 5.216z"/>
          </svg>
        );
      default:
        return (
          <svg className="w-5 h-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13.828 10.172a4 4 0 00-5.656 0l-4 4a4 4 0 105.656 5.656l1.102-1.101m-.758-4.899a4 4 0 005.656 0l4-4a4 4 0 00-5.656-5.656l-1.1 1.1" />
          </svg>
        );
    }
  };

  const getIntegrationColor = (type: string) => {
    switch (type) {
      case 'github':
        return 'bg-caravela-blue';
      case 'slack':
        return 'bg-caravela-blue-light';
      case 'jira':
        return 'bg-caravela-teal';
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
    </div>
  );
};
