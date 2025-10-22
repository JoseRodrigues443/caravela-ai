import { useState } from 'react';
import { invoke } from '@tauri-apps/api/core';
import { useTheme } from './hooks/useTheme';
import { icons } from './icons';

function App() {
  const [activeTab, setActiveTab] = useState('home');
  const { theme, toggleTheme } = useTheme();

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
        <div className="flex space-x-1 window-controls">
          <button 
            className="w-3 h-3 bg-red-500 rounded-full hover:bg-red-600 transition-colors"
            onClick={() => invoke('hide_window')}
            title="Close"
          ></button>
          <button 
            className="w-3 h-3 bg-yellow-500 rounded-full hover:bg-yellow-600 transition-colors"
            onClick={() => invoke('minimize_window')}
            title="Minimize"
          ></button>
          <button 
            className="w-3 h-3 bg-green-500 rounded-full hover:bg-green-600 transition-colors"
            onClick={() => invoke('center_window')}
            title="Center Window"
          ></button>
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
          <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
            <path d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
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
          onClick={() => setActiveTab('settings')}
          className={`px-4 py-3 text-sm font-medium transition-all ${
            activeTab === 'settings'
              ? 'text-caravela-teal border-b-2 border-caravela-teal'
              : 'text-muted-foreground hover:text-foreground'
          }`}
        >
          Settings
        </button>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-y-auto">
        {activeTab === 'home' && (
          <div className="p-4 space-y-4">
            <div className="text-sm font-medium text-foreground mb-3">AI Dashboard</div>
            
            <div className="glass border-caravela-teal/30 rounded-lg p-4">
              <div className="flex items-center space-x-3">
                <img 
                  src="/caravela-logo.png" 
                  alt="Caravela AI" 
                  className="w-10 h-10 rounded-lg"
                />
                <div>
                  <div className="text-sm font-medium text-foreground">Welcome to Caravela AI</div>
                  <div className="text-xs text-muted-foreground">Your intelligent workflow automation assistant</div>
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
                <div className="flex items-center space-x-3 text-xs text-muted-foreground">
                  <div className="w-2 h-2 bg-caravela-teal rounded-full"></div>
                  <span>GitHub PR → Jira Task workflow executed</span>
                </div>
                <div className="flex items-center space-x-3 text-xs text-muted-foreground">
                  <div className="w-2 h-2 bg-caravela-blue rounded-full"></div>
                  <span>Calendar → Slack notification sent</span>
                </div>
                <div className="flex items-center space-x-3 text-xs text-muted-foreground">
                  <div className="w-2 h-2 bg-yellow-500 rounded-full"></div>
                  <span>Jira → GitHub sync paused</span>
                </div>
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
            
            <div className="flex-1 flex flex-col space-y-3">
              <div className="flex items-center justify-between p-3 glass rounded-lg card-hover">
                <div className="flex items-center space-x-3">
                  <div className="w-8 h-8 bg-caravela-blue rounded-lg flex items-center justify-center">
                    <svg viewBox={icons.github.viewBox} fill="currentColor" className="w-5 h-5 text-white">
                      <path d={icons.github.path} />
                    </svg>
                  </div>
                  <div>
                    <div className="text-sm font-medium text-foreground">GitHub</div>
                    <div className="text-xs text-muted-foreground">Connected</div>
                  </div>
                </div>
                <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-caravela-teal/20 text-caravela-teal">
                  Active
                </span>
              </div>

              <div className="flex items-center justify-between p-3 glass rounded-lg card-hover">
                <div className="flex items-center space-x-3">
                  <div className="w-8 h-8 bg-caravela-teal rounded-lg flex items-center justify-center">
                    <svg viewBox={icons.jira.viewBox} fill="currentColor" className="w-5 h-5 text-white">
                      <path d={icons.jira.path} />
                    </svg>
                  </div>
                  <div>
                    <div className="text-sm font-medium text-foreground">Jira</div>
                    <div className="text-xs text-muted-foreground">Connected</div>
                  </div>
                </div>
                <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-caravela-teal/20 text-caravela-teal">
                  Active
                </span>
              </div>

              <div className="flex items-center justify-between p-3 glass rounded-lg card-hover">
                <div className="flex items-center space-x-3">
                  <div className="w-8 h-8 bg-caravela-blue-light rounded-lg flex items-center justify-center">
                    <svg viewBox={icons.slack.viewBox} fill="currentColor" className="w-5 h-5 text-white">
                      <path d={icons.slack.path} />
                    </svg>
                  </div>
                  <div>
                    <div className="text-sm font-medium text-foreground">Slack</div>
                    <div className="text-xs text-muted-foreground">Connected</div>
                  </div>
                </div>
                <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-caravela-teal/20 text-caravela-teal">
                  Active
                </span>
              </div>
            </div>

            <button className="w-full p-3 border-2 border-dashed border-border rounded-lg text-muted-foreground hover:border-caravela-teal hover:text-caravela-teal transition-colors">
              <span className="text-sm">+ Add Integration</span>
            </button>
          </div>
        )}

        {activeTab === 'settings' && (
          <div className="p-4 space-y-4">
            <div className="text-sm font-medium text-foreground mb-3">Application Settings</div>
            
            <div className="space-y-4">
              <div className="flex items-center justify-between">
                <div>
                  <div className="text-sm font-medium text-foreground">Dark Mode</div>
                  <div className="text-xs text-muted-foreground">
                    {theme === 'dark' ? 'Dark theme enabled' : 'Light theme enabled'}
                  </div>
                </div>
                <button 
                  className={`w-11 h-6 rounded-full relative transition-colors ${
                    theme === 'dark' ? 'bg-caravela-teal' : 'bg-muted'
                  }`}
                  onClick={toggleTheme}
                >
                  <div className={`w-4 h-4 bg-white rounded-full absolute top-1 transition-all ${
                    theme === 'dark' ? 'right-1' : 'left-1'
                  }`}></div>
                </button>
              </div>

              <div className="flex items-center justify-between">
                <div>
                  <div className="text-sm font-medium text-foreground">Always on Top</div>
                  <div className="text-xs text-muted-foreground">Keep window above other applications</div>
                </div>
                <button 
                  className="w-11 h-6 bg-caravela-teal rounded-full relative"
                  onClick={() => invoke('toggle_always_on_top')}
                >
                  <div className="w-4 h-4 bg-white rounded-full absolute right-1 top-1"></div>
                </button>
              </div>

              <div className="flex items-center justify-between">
                <div>
                  <div className="text-sm font-medium text-foreground">Auto-start</div>
                  <div className="text-xs text-muted-foreground">Launch Caravela AI on system startup</div>
                </div>
                <button className="w-11 h-6 bg-muted rounded-full relative">
                  <div className="w-4 h-4 bg-white rounded-full absolute left-1 top-1"></div>
                </button>
              </div>

              <div className="flex items-center justify-between">
                <div>
                  <div className="text-sm font-medium text-foreground">Notifications</div>
                  <div className="text-xs text-muted-foreground">Show desktop notifications for events</div>
                </div>
                <button className="w-11 h-6 bg-caravela-teal rounded-full relative">
                  <div className="w-4 h-4 bg-white rounded-full absolute right-1 top-1"></div>
                </button>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}

export default App;