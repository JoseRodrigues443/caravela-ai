import { useState, useEffect } from 'react';

// Extend Window interface for Tauri
declare global {
  interface Window {
    __TAURI__?: any;
  }
}

export interface AppSettings {
  dark_mode: boolean;
  always_on_top: boolean;
  auto_start: boolean;
  notifications: boolean;
}

// Check if we're in Tauri environment
const isTauri = typeof window !== 'undefined' && window.__TAURI__;

export function useSettings() {
  const [settings, setSettings] = useState<AppSettings>({
    dark_mode: true,
    always_on_top: true,
    auto_start: false,
    notifications: true,
  });
  const [loading, setLoading] = useState(true);

  // Load settings on mount
  useEffect(() => {
    loadSettings();
  }, []);

  const loadSettings = async () => {
    try {
      if (isTauri) {
        const { invoke } = await import('@tauri-apps/api/core');
        const loadedSettings = await invoke<AppSettings>('get_settings');
        setSettings(loadedSettings);
      } else {
        // Fallback to localStorage in browser mode
        const stored = localStorage.getItem('caravela-settings');
        if (stored) {
          const loadedSettings = JSON.parse(stored) as AppSettings;
          setSettings(loadedSettings);
        }
      }
    } catch (error) {
      console.error('Failed to load settings:', error);
      // Fallback to localStorage in case of error
      const stored = localStorage.getItem('caravela-settings');
      if (stored) {
        const loadedSettings = JSON.parse(stored) as AppSettings;
        setSettings(loadedSettings);
      }
    } finally {
      setLoading(false);
    }
  };

  const updateSettings = async (newSettings: Partial<AppSettings>) => {
    try {
      const updatedSettings = { ...settings, ...newSettings };
      console.log('Updating settings:', updatedSettings);
      
      // Update state immediately for UI responsiveness
      setSettings(updatedSettings);
      
      if (isTauri) {
        const { invoke } = await import('@tauri-apps/api/core');
        await invoke('update_settings', { settings: updatedSettings });
      } else {
        // Fallback to localStorage in browser mode
        localStorage.setItem('caravela-settings', JSON.stringify(updatedSettings));
      }
      
      console.log('Settings updated successfully');
    } catch (error) {
      console.error('Failed to update settings:', error);
      // Fallback to localStorage in case of error
      const updatedSettings = { ...settings, ...newSettings };
      localStorage.setItem('caravela-settings', JSON.stringify(updatedSettings));
      setSettings(updatedSettings);
      throw error;
    }
  };

  const toggleDarkMode = async () => {
    const newValue = !settings.dark_mode;
    console.log('Toggling dark mode from', settings.dark_mode, 'to', newValue);
    await updateSettings({ dark_mode: newValue });
  };

  const toggleAlwaysOnTop = async () => {
    try {
      if (isTauri) {
        const { invoke } = await import('@tauri-apps/api/core');
        const newValue = await invoke<boolean>('toggle_always_on_top');
        await updateSettings({ always_on_top: newValue });
      } else {
        // Fallback for browser mode
        const newValue = !settings.always_on_top;
        await updateSettings({ always_on_top: newValue });
      }
    } catch (error) {
      console.error('Failed to toggle always on top:', error);
      // Fallback for browser mode
      const newValue = !settings.always_on_top;
      await updateSettings({ always_on_top: newValue });
    }
  };

  const toggleAutoStart = async () => {
    try {
      if (isTauri) {
        const { invoke } = await import('@tauri-apps/api/core');
        const newValue = await invoke<boolean>('toggle_auto_start');
        await updateSettings({ auto_start: newValue });
      } else {
        // Fallback for browser mode
        const newValue = !settings.auto_start;
        await updateSettings({ auto_start: newValue });
      }
    } catch (error) {
      console.error('Failed to toggle auto start:', error);
      // Fallback for browser mode
      const newValue = !settings.auto_start;
      await updateSettings({ auto_start: newValue });
    }
  };

  const toggleNotifications = async () => {
    const newValue = !settings.notifications;
    await updateSettings({ notifications: newValue });
  };

  const sendTestNotification = async () => {
    try {
      if (isTauri) {
        const { invoke } = await import('@tauri-apps/api/core');
        await invoke('send_notification', {
          title: 'Caravela AI',
          body: 'This is a test notification!',
        });
      } else {
        // Fallback to browser notifications
        if ('Notification' in window && Notification.permission === 'granted') {
          new Notification('Caravela AI', {
            body: 'This is a test notification!',
          });
        } else if ('Notification' in window && Notification.permission !== 'denied') {
          const permission = await Notification.requestPermission();
          if (permission === 'granted') {
            new Notification('Caravela AI', {
              body: 'This is a test notification!',
            });
          }
        }
      }
    } catch (error) {
      console.error('Failed to send notification:', error);
      throw error;
    }
  };

  return {
    settings,
    loading,
    toggleDarkMode,
    toggleAlwaysOnTop,
    toggleAutoStart,
    toggleNotifications,
    sendTestNotification,
  };
}
