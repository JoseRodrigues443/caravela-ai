import { useEffect } from 'react';
import { useSettings } from './useSettings';

export type Theme = 'light' | 'dark';

export function useTheme() {
  const { settings, loading: settingsLoading } = useSettings();

  // Apply theme directly from settings to DOM
  useEffect(() => {
    if (!settingsLoading) {
      const root = document.documentElement;
      const isDark = settings.dark_mode;
      
      console.log('Theme hook: applying theme', isDark ? 'dark' : 'light', 'based on settings:', settings.dark_mode);
      
      // Apply the theme to the HTML element
      if (isDark) {
        root.classList.add('dark');
      } else {
        root.classList.remove('dark');
      }
      
      console.log('Theme applied to DOM:', isDark ? 'dark' : 'light');
    }
  }, [settings.dark_mode, settingsLoading]);

  // Return the current theme for components that need it
  const theme: Theme = settings.dark_mode ? 'dark' : 'light';
  
  return { theme };
}

