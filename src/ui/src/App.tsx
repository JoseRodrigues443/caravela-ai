import { useState } from 'react';
import { invoke } from '@tauri-apps/api/core';
import { useTheme } from './hooks/useTheme';

function App() {
  const [activeTab, setActiveTab] = useState('home');
  const { theme, toggleTheme } = useTheme();

  return (
    <div className="h-screen bg-white dark:bg-gray-900 flex flex-col">
      {/* Header */}
      <div className="flex items-center justify-between p-4 border-b border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800">
        <div className="flex items-center space-x-2">
          <img 
            src="/caravela-logo.png" 
            alt="Caravela AI" 
            className="w-8 h-8 rounded-lg"
          />
          <span className="font-semibold text-gray-900 dark:text-gray-100">Caravela AI</span>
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
      <div className="flex border-b border-gray-200 dark:border-gray-700">
        <button
          onClick={() => setActiveTab('home')}
          className={`px-4 py-3 text-sm font-medium flex items-center space-x-2 ${
            activeTab === 'home'
              ? 'text-blue-600 dark:text-blue-400 border-b-2 border-blue-600 dark:border-blue-400'
              : 'text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-gray-100'
          }`}
        >
          <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
            <path d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <span>Home</span>
        </button>
        <button
          onClick={() => setActiveTab('workflows')}
          className={`px-4 py-3 text-sm font-medium ${
            activeTab === 'workflows'
              ? 'text-blue-600 dark:text-blue-400 border-b-2 border-blue-600 dark:border-blue-400'
              : 'text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-gray-100'
          }`}
        >
          Workflows
        </button>
        <button
          onClick={() => setActiveTab('integrations')}
          className={`px-4 py-3 text-sm font-medium ${
            activeTab === 'integrations'
              ? 'text-blue-600 dark:text-blue-400 border-b-2 border-blue-600 dark:border-blue-400'
              : 'text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-gray-100'
          }`}
        >
          Integrations
        </button>
        <button
          onClick={() => setActiveTab('settings')}
          className={`px-4 py-3 text-sm font-medium ${
            activeTab === 'settings'
              ? 'text-blue-600 dark:text-blue-400 border-b-2 border-blue-600 dark:border-blue-400'
              : 'text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-gray-100'
          }`}
        >
          Settings
        </button>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-y-auto">
        {activeTab === 'home' && (
          <div className="p-4 space-y-4">
            <div className="text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">AI Dashboard</div>
            
            <div className="bg-gradient-to-r from-blue-50 to-purple-50 dark:from-blue-900/20 dark:to-purple-900/20 border border-blue-200 dark:border-blue-800 rounded-lg p-4">
              <div className="flex items-center space-x-3">
                <img 
                  src="/caravela-logo.png" 
                  alt="Caravela AI" 
                  className="w-10 h-10 rounded-lg"
                />
                <div>
                  <div className="text-sm font-medium text-gray-900 dark:text-gray-100">Welcome to Caravela AI</div>
                  <div className="text-xs text-gray-600 dark:text-gray-400">Your intelligent workflow automation assistant</div>
                </div>
              </div>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div className="bg-green-50 dark:bg-green-900/20 border border-green-200 dark:border-green-800 rounded-lg p-3">
                <div className="text-lg font-bold text-green-900 dark:text-green-100">3</div>
                <div className="text-xs text-green-700 dark:text-green-300">Active Workflows</div>
              </div>
              <div className="bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 rounded-lg p-3">
                <div className="text-lg font-bold text-blue-900 dark:text-blue-100">3</div>
                <div className="text-xs text-blue-700 dark:text-blue-300">Integrations</div>
              </div>
            </div>

            <div className="space-y-3">
              <div className="text-xs font-medium text-gray-600 dark:text-gray-400 uppercase tracking-wide">Recent Activity</div>
              <div className="space-y-2">
                <div className="flex items-center space-x-3 text-xs text-gray-600 dark:text-gray-400">
                  <div className="w-2 h-2 bg-green-500 rounded-full"></div>
                  <span>GitHub PR → Jira Task workflow executed</span>
                </div>
                <div className="flex items-center space-x-3 text-xs text-gray-600 dark:text-gray-400">
                  <div className="w-2 h-2 bg-blue-500 rounded-full"></div>
                  <span>Calendar → Slack notification sent</span>
                </div>
                <div className="flex items-center space-x-3 text-xs text-gray-600 dark:text-gray-400">
                  <div className="w-2 h-2 bg-yellow-500 rounded-full"></div>
                  <span>Jira → GitHub sync paused</span>
                </div>
              </div>
            </div>
          </div>
        )}

        {activeTab === 'workflows' && (
          <div className="p-4 h-full flex flex-col">
            <div className="text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">Active Workflows</div>
            
            <div className="flex-1 flex flex-col space-y-4">
              <div className="bg-gray-50 dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg p-4 hover:bg-gray-100 dark:hover:bg-gray-750 transition-colors cursor-pointer">
                <div className="flex items-start justify-between">
                  <div className="flex-1">
                    <div className="text-sm font-medium text-gray-900 dark:text-gray-100 mb-1">
                      GitHub PR → Jira Task
                    </div>
                    <div className="text-xs text-gray-600 dark:text-gray-400">
                      Automatically creates Jira tasks when new GitHub PRs are opened
                    </div>
                    <div className="flex items-center mt-2 space-x-2">
                      <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-green-100 dark:bg-green-900 text-green-800 dark:text-green-200">
                        Active
                      </span>
                    </div>
                  </div>
                  <div className="w-8 h-8 bg-orange-100 dark:bg-orange-900 rounded-lg flex items-center justify-center ml-3">
                    <span className="text-orange-600 dark:text-orange-300 text-xs">GJ</span>
                  </div>
                </div>
              </div>

              <div className="bg-gray-50 dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg p-4 hover:bg-gray-100 dark:hover:bg-gray-750 transition-colors cursor-pointer">
                <div className="flex items-start justify-between">
                  <div className="flex-1">
                    <div className="text-sm font-medium text-gray-900 dark:text-gray-100 mb-1">
                      Calendar → Slack
                    </div>
                    <div className="text-xs text-gray-600 dark:text-gray-400">
                      Sends notifications to Slack when calendar events are created
                    </div>
                    <div className="flex items-center mt-2 space-x-2">
                      <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-green-100 dark:bg-green-900 text-green-800 dark:text-green-200">
                        Active
                      </span>
                    </div>
                  </div>
                  <div className="w-8 h-8 bg-purple-100 dark:bg-purple-900 rounded-lg flex items-center justify-center ml-3">
                    <span className="text-purple-600 dark:text-purple-300 text-xs">CS</span>
                  </div>
                </div>
              </div>

              <div className="bg-gray-50 dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg p-4 hover:bg-gray-100 dark:hover:bg-gray-750 transition-colors cursor-pointer">
                <div className="flex items-start justify-between">
                  <div className="flex-1">
                    <div className="text-sm font-medium text-gray-900 dark:text-gray-100 mb-1">
                      Jira → GitHub
                    </div>
                    <div className="text-xs text-gray-600 dark:text-gray-400">
                      Updates GitHub issues when Jira tickets change status
                    </div>
                    <div className="flex items-center mt-2 space-x-2">
                      <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-yellow-100 dark:bg-yellow-900 text-yellow-800 dark:text-yellow-200">
                        Paused
                      </span>
                    </div>
                  </div>
                  <div className="w-8 h-8 bg-blue-100 dark:bg-blue-900 rounded-lg flex items-center justify-center ml-3">
                    <span className="text-blue-600 dark:text-blue-300 text-xs">JG</span>
                  </div>
                </div>
              </div>
            </div>

            <button className="w-full mt-6 p-3 border-2 border-dashed border-gray-300 dark:border-gray-600 rounded-lg text-gray-600 dark:text-gray-400 hover:border-gray-400 dark:hover:border-gray-500 hover:text-gray-700 dark:hover:text-gray-300 transition-colors">
              <span className="text-sm">+ Create New Workflow</span>
            </button>
          </div>
        )}

        {activeTab === 'integrations' && (
          <div className="p-4 h-full flex flex-col">
            <div className="text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">Connected Services</div>
            
            <div className="flex-1 flex flex-col space-y-3">
              <div className="flex items-center justify-between p-3 bg-gray-50 dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg">
                <div className="flex items-center space-x-3">
                  <div className="w-8 h-8 bg-gray-800 dark:bg-gray-700 rounded-lg flex items-center justify-center">
                    <span className="text-white text-xs font-bold">GH</span>
                  </div>
                  <div>
                    <div className="text-sm font-medium text-gray-900 dark:text-gray-100">GitHub</div>
                    <div className="text-xs text-gray-600 dark:text-gray-400">Connected</div>
                  </div>
                </div>
                <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-green-100 dark:bg-green-900 text-green-800 dark:text-green-200">
                  Active
                </span>
              </div>

              <div className="flex items-center justify-between p-3 bg-gray-50 dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg">
                <div className="flex items-center space-x-3">
                  <div className="w-8 h-8 bg-blue-600 rounded-lg flex items-center justify-center">
                    <span className="text-white text-xs font-bold">JI</span>
                  </div>
                  <div>
                    <div className="text-sm font-medium text-gray-900 dark:text-gray-100">Jira</div>
                    <div className="text-xs text-gray-600 dark:text-gray-400">Connected</div>
                  </div>
                </div>
                <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-green-100 dark:bg-green-900 text-green-800 dark:text-green-200">
                  Active
                </span>
              </div>

              <div className="flex items-center justify-between p-3 bg-gray-50 dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg">
                <div className="flex items-center space-x-3">
                  <div className="w-8 h-8 bg-purple-600 rounded-lg flex items-center justify-center">
                    <span className="text-white text-xs font-bold">SL</span>
                  </div>
                  <div>
                    <div className="text-sm font-medium text-gray-900 dark:text-gray-100">Slack</div>
                    <div className="text-xs text-gray-600 dark:text-gray-400">Connected</div>
                  </div>
                </div>
                <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-green-100 dark:bg-green-900 text-green-800 dark:text-green-200">
                  Active
                </span>
              </div>
            </div>

            <button className="w-full p-3 border-2 border-dashed border-gray-300 dark:border-gray-600 rounded-lg text-gray-600 dark:text-gray-400 hover:border-gray-400 dark:hover:border-gray-500 hover:text-gray-700 dark:hover:text-gray-300 transition-colors">
              <span className="text-sm">+ Add Integration</span>
            </button>
          </div>
        )}

        {activeTab === 'settings' && (
          <div className="p-4 space-y-4">
            <div className="text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">Application Settings</div>
            
            <div className="space-y-4">
              <div className="flex items-center justify-between">
                <div>
                  <div className="text-sm font-medium text-gray-900 dark:text-gray-100">Dark Mode</div>
                  <div className="text-xs text-gray-600 dark:text-gray-400">
                    {theme === 'dark' ? 'Dark theme enabled' : 'Light theme enabled'}
                  </div>
                </div>
                <button 
                  className={`w-11 h-6 rounded-full relative transition-colors ${
                    theme === 'dark' ? 'bg-blue-600' : 'bg-gray-300 dark:bg-gray-600'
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
                  <div className="text-sm font-medium text-gray-900 dark:text-gray-100">Always on Top</div>
                  <div className="text-xs text-gray-600 dark:text-gray-400">Keep window above other applications</div>
                </div>
                <button 
                  className="w-11 h-6 bg-blue-600 rounded-full relative"
                  onClick={() => invoke('toggle_always_on_top')}
                >
                  <div className="w-4 h-4 bg-white rounded-full absolute right-1 top-1"></div>
                </button>
              </div>

              <div className="flex items-center justify-between">
                <div>
                  <div className="text-sm font-medium text-gray-900 dark:text-gray-100">Auto-start</div>
                  <div className="text-xs text-gray-600 dark:text-gray-400">Launch Caravela AI on system startup</div>
                </div>
                <button className="w-11 h-6 bg-gray-300 dark:bg-gray-600 rounded-full relative">
                  <div className="w-4 h-4 bg-white rounded-full absolute left-1 top-1"></div>
                </button>
              </div>

              <div className="flex items-center justify-between">
                <div>
                  <div className="text-sm font-medium text-gray-900 dark:text-gray-100">Notifications</div>
                  <div className="text-xs text-gray-600 dark:text-gray-400">Show desktop notifications for events</div>
                </div>
                <button className="w-11 h-6 bg-blue-600 rounded-full relative">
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