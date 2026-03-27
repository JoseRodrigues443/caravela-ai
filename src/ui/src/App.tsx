import { useState, useEffect } from 'react';
import { useTheme } from './hooks/useTheme';
import { useSettings } from './hooks/useSettings';
import { icons } from './icons';
import { apiClient, GenericNotification, AISuggestion, Service } from './api/client';
import { IntegrationSelector } from './components/IntegrationSelector';
import { IntegrationsList } from './components/IntegrationsList';
import { AISettings } from './components/AISettings';
import { DevMode } from './components/DevMode';
import { NotificationProvider, useNotifications } from './context/NotificationContext';
import { getAppMode } from './config';

// Extend Window interface for Tauri
declare global {
  interface Window {
    __TAURI__?: any;
  }
}

// Check if we're in Tauri environment
const isTauri = globalThis.window?.__TAURI__ !== undefined;

function AppContent() {
  const [activeTab, setActiveTab] = useState('home');
  const [recentNotifications, setRecentNotifications] = useState<GenericNotification[]>([]);
  const [aiSuggestion, setAiSuggestion] = useState<AISuggestion | null>(null);
  const [loading, setLoading] = useState(true);
  const [showIntegrationModal, setShowIntegrationModal] = useState(false);
  const [integrationRefreshTrigger, setIntegrationRefreshTrigger] = useState(0);
  const [settingsTab, setSettingsTab] = useState('app');
  
  const { connectionStatus, notificationPermission, requestNotificationPermission } = useNotifications();
  
  useTheme(); // Keep this for theme application
  const { 
    settings, 
    loading: settingsLoading,
    toggleDarkMode,
    toggleAlwaysOnTop, 
    toggleAutoStart
  } = useSettings();

  // Debug logging
  console.log('App render - settings:', settings, 'loading:', settingsLoading);

  // Fetch data on component mount
  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true);
        const [notificationsResponse, aiResponse] = await Promise.all([
          apiClient.getNotifications(5, 0),
          apiClient.getAISuggestions()
        ]);
        
        setRecentNotifications(notificationsResponse.data || []);
        setAiSuggestion(aiResponse);
      } catch (error) {
        console.error('Failed to fetch data:', error);
        // Set fallback data
        setRecentNotifications([]);
        
        // Check if the error is due to AI being disabled
        const errorMessage = error instanceof Error ? error.message : 'Failed to fetch data';
        if (errorMessage.includes('AI features are disabled')) {
          setAiSuggestion({ 
            suggestion: "AI features are disabled. Enable AI in settings to get suggestions.", 
            timestamp: new Date().toISOString() 
          });
        } else {
          setAiSuggestion({ suggestion: "Lets make the world greater together", timestamp: new Date().toISOString() });
        }
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, []);

  // Handle dark mode toggle directly from settings
  const handleDarkModeToggle = async () => {
    console.log('Dark mode button clicked, current state:', settings.dark_mode);
    await toggleDarkMode();
    console.log('After toggle, new state should be:', !settings.dark_mode);
  };

  // Handle integration registration success
  const handleIntegrationSuccess = (service: Service) => {
    console.log('Integration registered successfully:', service);
    setShowIntegrationModal(false);
    // Trigger a refresh of the integrations list
    setIntegrationRefreshTrigger(prev => prev + 1);
  };

  // Helper function to get notification color based on source
  const getNotificationColor = (source: string) => {
    switch (source) {
      case 'github':
        return 'bg-caravela-teal';
      case 'jira':
        return 'bg-yellow-500';
      case 'slack':
        return 'bg-caravela-blue';
      default:
        return 'bg-gray-500';
    }
  };

  // Helper function to render recent activity content
  const renderRecentActivity = () => {
    if (loading) {
      return <div className="text-xs text-muted-foreground">Loading notifications...</div>;
    }
    
    if (recentNotifications && recentNotifications.length > 0) {
      return recentNotifications.map((notification) => (
        <div key={notification.id} className="flex items-center space-x-3 text-xs text-muted-foreground">
          <div className={`w-2 h-2 rounded-full ${getNotificationColor(notification.source)}`}></div>
          <span>{notification.content}</span>
        </div>
      ));
    }
    
    return <div className="text-xs text-muted-foreground">No recent notifications</div>;
  };

  return (
    <div className="h-screen bg-background flex flex-col">
      {/* Header */}
      <div className="flex items-center justify-between p-4 border-b border-border bg-card">
        <div className="flex items-center space-x-2">
          <img 
            src="/caravela-logo.png" 
            alt="Caravela AI" 
            className="w-8 h-8 rounded-lg"
          />
          <span className="font-semibold text-gradient">Caravela AI</span>
        </div>
        <div className="flex items-center space-x-2">
          {/* Connection Status */}
          <div 
            className={`w-2 h-2 rounded-full ${
              connectionStatus === 'connected' ? 'bg-green-500' : 
              connectionStatus === 'connecting' ? 'bg-yellow-500' : 'bg-red-500'
            }`} 
            title={`Connection ${connectionStatus}`}
          />
          
          <div className="flex space-x-1 window-controls">
            <button 
              className="w-3 h-3 bg-red-500 rounded-full hover:bg-red-600 transition-colors"
              onClick={async () => {
                if (isTauri) {
                  const { invoke } = await import('@tauri-apps/api/core');
                  invoke('hide_window');
                } else {
                  globalThis.window.close();
                }
              }}
              title="Close"
            ></button>
            <button 
              className="w-3 h-3 bg-yellow-500 rounded-full hover:bg-yellow-600 transition-colors"
              onClick={async () => {
                if (isTauri) {
                  const { invoke } = await import('@tauri-apps/api/core');
                  invoke('minimize_window');
                } else {
                  // Browser doesn't support minimizing
                  console.log('Minimize window not available in browser');
                }
              }}
              title="Minimize"
            ></button>
            <button 
              className="w-3 h-3 bg-green-500 rounded-full hover:bg-green-600 transition-colors"
              onClick={async () => {
                if (isTauri) {
                  const { invoke } = await import('@tauri-apps/api/core');
                  invoke('center_window');
                } else {
                  // Browser fallback - could center the window if possible
                  console.log('Center window not available in browser');
                }
              }}
              title="Center Window"
            ></button>
          </div>
        </div>
      </div>

      {/* Navigation Tabs */}
      <div className="flex border-b border-border bg-card">
        <button
          onClick={() => setActiveTab('home')}
          className={`px-4 py-3 text-sm font-medium flex items-center space-x-2 transition-all ${
            activeTab === 'home'
              ? 'text-caravela-teal border-b-2 border-caravela-teal'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <svg viewBox={icons.AI.viewBox} fill="currentColor" className="w-4 h-4">
            <path d={icons.AI.path} />
          </svg>
          <span>Home</span>
        </button>
        <button
          onClick={() => setActiveTab('workflows')}
          className={`px-4 py-3 text-sm font-medium transition-all ${
            activeTab === 'workflows'
              ? 'text-caravela-teal border-b-2 border-caravela-teal'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          Workflows
        </button>
        <button
          onClick={() => setActiveTab('integrations')}
          className={`px-4 py-3 text-sm font-medium transition-all ${
            activeTab === 'integrations'
              ? 'text-caravela-teal border-b-2 border-caravela-teal'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          Integrations
        </button>
        <button
          type="button"
          onClick={() => setActiveTab('settings')}
          title="Settings"
          aria-label="Settings"
          className={`px-4 py-3 transition-all ${
            activeTab === 'settings'
              ? 'text-caravela-teal border-b-2 border-caravela-teal'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <svg viewBox={icons.Settings.viewBox} fill="currentColor" className="w-5 h-5">
            <path d={icons.Settings.path} />
          </svg>
        </button>
        <button
          onClick={() => setActiveTab('dev')}
          title="Dev Mode"
          className={`px-4 py-3 transition-all ${
            activeTab === 'dev'
              ? 'text-caravela-teal border-b-2 border-caravela-teal'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          <svg viewBox={icons.Code.viewBox} fill="currentColor" className="w-5 h-5">
            <path d={icons.Code.path} />
          </svg>
        </button>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-y-auto">
        {activeTab === 'home' && (
          <div className="p-4 space-y-4">
            <div className="glass border-caravela-teal/30 rounded-lg p-4">
              <div className="flex items-center space-x-3">
                <svg viewBox={icons.AI.viewBox} fill="currentColor" className="w-10 h-10 rounded-lg text-caravela-teal">
                  <path d={icons.AI.path} />
                </svg>
                <div className="flex-1">
                  <div className="text-sm font-medium text-foreground">Welcome to Caravela AI</div>
                  <div className="text-xs text-muted-foreground">Your intelligent workflow automation assistant</div>
                  {loading ? (
                    <div className="text-xs text-muted-foreground mt-1">Loading suggestion...</div>
                  ) : (
                    <div className={`text-xs mt-1 font-medium ${
                      aiSuggestion?.suggestion?.includes('AI features are disabled') 
                        ? 'text-orange-500' 
                        : 'text-caravela-teal'
                    }`}>
                      {aiSuggestion?.suggestion || "Lets make the world greater together"}
                    </div>
                  )}
                </div>
              </div>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div className="glass border-caravela-teal/30 rounded-lg p-3 card-hover">
                <div className="text-lg font-bold text-caravela-teal">3</div>
                <div className="text-xs text-muted-foreground">Active Workflows</div>
              </div>
              <div className="glass border-caravela-blue/30 rounded-lg p-3 card-hover">
                <div className="text-lg font-bold text-caravela-blue">3</div>
                <div className="text-xs text-muted-foreground">Integrations</div>
              </div>
            </div>

            <div className="space-y-3">
              <div className="text-xs font-medium text-muted-foreground uppercase tracking-wide">Recent Activity</div>
              <div className="space-y-2">
                {renderRecentActivity()}
              </div>
            </div>
          </div>
        )}

        {activeTab === 'workflows' && (
          <div className="p-4 h-full flex flex-col">
            <div className="text-sm font-medium text-foreground mb-3">Active Workflows</div>
            
            <div className="flex-1 flex flex-col space-y-4">
              <div className="glass rounded-lg p-4 card-hover cursor-pointer">
                <div className="flex items-start justify-between">
                  <div className="flex-1">
                    <div className="text-sm font-medium text-foreground mb-1">
                      GitHub PR → Jira Task
                    </div>
                    <div className="text-xs text-muted-foreground">
                      Automatically creates Jira tasks when new GitHub PRs are opened
                    </div>
                    <div className="flex items-center mt-2 space-x-2">
                      <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-caravela-teal/20 text-caravela-teal">
                        Active
                      </span>
                    </div>
                  </div>
                  <div className="w-8 h-8 bg-caravela-teal/20 rounded-lg flex items-center justify-center ml-3">
                    <div className="flex items-center space-x-1">
                      <svg viewBox={icons.github.viewBox} fill="currentColor" className="w-3 h-3 text-caravela-teal">
                        <path d={icons.github.path} />
                      </svg>
                      <svg viewBox={icons.jira.viewBox} fill="currentColor" className="w-3 h-3 text-caravela-teal">
                        <path d={icons.jira.path} />
                      </svg>
                    </div>
                  </div>
                </div>
              </div>

              <div className="glass rounded-lg p-4 card-hover cursor-pointer">
                <div className="flex items-start justify-between">
                  <div className="flex-1">
                    <div className="text-sm font-medium text-foreground mb-1">
                      Calendar → Slack
                    </div>
                    <div className="text-xs text-muted-foreground">
                      Sends notifications to Slack when calendar events are created
                    </div>
                    <div className="flex items-center mt-2 space-x-2">
                      <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-caravela-teal/20 text-caravela-teal">
                        Active
                      </span>
                    </div>
                  </div>
                  <div className="w-8 h-8 bg-caravela-blue/20 rounded-lg flex items-center justify-center ml-3">
                    <div className="flex items-center space-x-1">
                      <svg viewBox={icons.calendar.viewBox} fill="currentColor" className="w-3 h-3 text-caravela-blue">
                        <path d={icons.calendar.path} />
                      </svg>
                      <svg viewBox={icons.slack.viewBox} fill="currentColor" className="w-3 h-3 text-caravela-blue">
                        <path d={icons.slack.path} />
                      </svg>
                    </div>
                  </div>
                </div>
              </div>

              <div className="glass rounded-lg p-4 card-hover cursor-pointer">
                <div className="flex items-start justify-between">
                  <div className="flex-1">
                    <div className="text-sm font-medium text-foreground mb-1">
                      Jira → GitHub
                    </div>
                    <div className="text-xs text-muted-foreground">
                      Updates GitHub issues when Jira tickets change status
                    </div>
                    <div className="flex items-center mt-2 space-x-2">
                      <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-yellow-500/20 text-yellow-600 dark:text-yellow-500">
                        Paused
                      </span>
                    </div>
                  </div>
                  <div className="w-8 h-8 bg-caravela-blue/20 rounded-lg flex items-center justify-center ml-3">
                    <div className="flex items-center space-x-1">
                      <svg viewBox={icons.jira.viewBox} fill="currentColor" className="w-3 h-3 text-caravela-blue">
                        <path d={icons.jira.path} />
                      </svg>
                      <svg viewBox={icons.github.viewBox} fill="currentColor" className="w-3 h-3 text-caravela-blue">
                        <path d={icons.github.path} />
                      </svg>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <button className="w-full mt-6 p-3 border-2 border-dashed border-border rounded-lg text-muted-foreground hover:border-caravela-teal hover:text-caravela-teal transition-colors">
              <span className="text-sm">+ Create New Workflow</span>
            </button>
          </div>
        )}

        {activeTab === 'integrations' && (
          <div className="p-4 h-full flex flex-col">
            <div className="text-sm font-medium text-foreground mb-3">Connected Services</div>
            
            <div className="flex-1 flex flex-col">
              <IntegrationsList 
                onAddIntegration={() => setShowIntegrationModal(true)} 
                refreshTrigger={integrationRefreshTrigger}
              />
            </div>

            <button 
              onClick={() => setShowIntegrationModal(true)}
              className="w-full p-3 border-2 border-dashed border-border rounded-lg text-muted-foreground hover:border-caravela-teal hover:text-caravela-teal transition-colors"
            >
              <span className="text-sm">+ Add Integration</span>
            </button>
          </div>
        )}

        {activeTab === 'settings' && (
          <div className="h-full flex flex-col">
            {/* Settings Tabs */}
            <div className="flex border-b border-border">
              <button
                onClick={() => setSettingsTab('app')}
                className={`px-4 py-3 text-sm font-medium transition-all ${
                  settingsTab === 'app'
                    ? 'text-caravela-teal border-b-2 border-caravela-teal'
                    : 'text-muted-foreground hover:text-foreground'
                }`}
              >
                App Settings
              </button>
              <button
                onClick={() => setSettingsTab('ai')}
                className={`px-4 py-3 text-sm font-medium transition-all ${
                  settingsTab === 'ai'
                    ? 'text-caravela-teal border-b-2 border-caravela-teal'
                    : 'text-muted-foreground hover:text-foreground'
                }`}
              >
                AI Settings
              </button>
            </div>

            {/* Settings Content */}
            <div className="flex-1 overflow-y-auto">
              {settingsTab === 'app' && (
                <div className="p-4 space-y-4">
                  <div className="text-sm font-medium text-foreground mb-3">Application Settings</div>

                  <div className="flex items-center justify-between pb-3 border-b border-border/50">
                    <div>
                      <div className="text-sm font-medium text-foreground">Environment</div>
                    </div>
                    <span className="text-xs font-semibold tracking-wide px-2.5 py-1 rounded-md bg-muted text-foreground border border-border">
                      {getAppMode().toUpperCase()}
                    </span>
                  </div>
                  
                  {settingsLoading ? (
                    <div className="flex items-center justify-center py-8">
                      <div className="text-sm text-muted-foreground">Loading settings...</div>
                    </div>
                  ) : (
                    <div className="space-y-4">
                      <div className="flex items-center justify-between">
                        <div>
                          <div className="text-sm font-medium text-foreground">Dark Mode</div>
                          <div className="text-xs text-muted-foreground">
                            {settings.dark_mode ? 'Dark theme enabled' : 'Light theme enabled'}
                          </div>
                        </div>
                        <button 
                          className={`w-11 h-6 rounded-full relative transition-colors ${
                            settings.dark_mode ? 'bg-caravela-teal' : 'bg-muted'
                          }`}
                          onClick={handleDarkModeToggle}
                        >
                          <div className={`w-4 h-4 bg-white rounded-full absolute top-1 transition-all ${
                            settings.dark_mode ? 'right-1' : 'left-1'
                          }`}></div>
                        </button>
                      </div>

                      <div className="flex items-center justify-between">
                        <div>
                          <div className="text-sm font-medium text-foreground">Always on Top</div>
                          <div className="text-xs text-muted-foreground">Keep window above other applications</div>
                        </div>
                        <button 
                          className={`w-11 h-6 rounded-full relative transition-colors ${
                            settings.always_on_top ? 'bg-caravela-teal' : 'bg-muted'
                          }`}
                          onClick={toggleAlwaysOnTop}
                        >
                          <div className={`w-4 h-4 bg-white rounded-full absolute top-1 transition-all ${
                            settings.always_on_top ? 'right-1' : 'left-1'
                          }`}></div>
                        </button>
                      </div>

                      <div className="flex items-center justify-between">
                        <div>
                          <div className="text-sm font-medium text-foreground">Auto-start</div>
                          <div className="text-xs text-muted-foreground">Launch Caravela AI on system startup</div>
                        </div>
                        <button 
                          className={`w-11 h-6 rounded-full relative transition-colors ${
                            settings.auto_start ? 'bg-caravela-teal' : 'bg-muted'
                          }`}
                          onClick={toggleAutoStart}
                        >
                          <div className={`w-4 h-4 bg-white rounded-full absolute top-1 transition-all ${
                            settings.auto_start ? 'right-1' : 'left-1'
                          }`}></div>
                        </button>
                      </div>

                      <div className="flex items-center justify-between">
                        <div>
                          <div className="text-sm font-medium text-foreground">OS Notifications</div>
                          <div className="text-xs text-muted-foreground">
                            {notificationPermission === 'granted' ? 'Permissions granted' : 
                             notificationPermission === 'denied' ? 'Permissions denied' : 'Permission not requested'}
                          </div>
                        </div>
                        {notificationPermission !== 'granted' && (
                          <button 
                            className="px-3 py-1 text-xs bg-caravela-teal text-white rounded hover:bg-caravela-teal/80 transition-colors"
                            onClick={requestNotificationPermission}
                          >
                            Enable
                          </button>
                        )}
                        {notificationPermission === 'granted' && (
                          <div className="w-2 h-2 bg-green-500 rounded-full" />
                        )}
                      </div>

                      {notificationPermission === 'granted' && (
                        <div className="pt-2">
                          <button 
                            className="w-full p-2 text-xs text-caravela-teal hover:text-caravela-teal/80 transition-colors"
                            onClick={() => {
                              new Notification('Caravela AI Test', {
                                body: 'This is a test notification from Caravela AI',
                                icon: '/caravela-logo.png',
                              });
                            }}
                          >
                            Test OS Notification
                          </button>
                        </div>
                      )}
                      
                      <div className="flex items-center justify-between pt-2 border-t border-border/50">
                        <div>
                          <div className="text-sm font-medium text-foreground">API Documentation</div>
                          <div className="text-xs text-muted-foreground">View Swagger API documentation</div>
                        </div>
                        <a 
                          href="http://localhost:8765/swagger/index.html"
                          target="_blank"
                          rel="noopener noreferrer"
                          className="px-3 py-1 text-xs bg-caravela-teal text-white rounded hover:bg-caravela-teal/80 transition-colors flex items-center no-underline"
                        >
                          Open Swagger
                          <svg xmlns="http://www.w3.org/2000/svg" className="h-3 w-3 ml-1" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14" />
                          </svg>
                        </a>
                      </div>
                    </div>
                  )}
                </div>
              )}

              {settingsTab === 'ai' && (
                <div className="p-4">
                  <AISettings />
                </div>
              )}
            </div>
          </div>
        )}

        {activeTab === 'dev' && (
          <DevMode />
        )}
      </div>

      {/* Integration Modal */}
      {showIntegrationModal && (
        <IntegrationSelector
          onClose={() => setShowIntegrationModal(false)}
          onSuccess={handleIntegrationSuccess}
        />
      )}

    </div>
  );
}

function App() {
  return (
    <NotificationProvider>
      <AppContent />
    </NotificationProvider>
  );
}

export default App;