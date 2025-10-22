import { useState, useEffect } from 'react';
import { useSettings } from './useSettings';

export type Theme = 'light' | 'dark';

export function useTheme() {
  const { settings, loading: settingsLoading } = useSettings();
  const [theme, setTheme] = useState<Theme>('dark'); // Default to dark theme

  // Apply theme immediately on mount and when theme changes
  useEffect(() => {
    const root = document.documentElement;
    
    // Apply the theme to the HTML element
    if (theme === 'dark') {
      root.classList.add('dark');
    } else {
      root.classList.remove('dark');
    }
    
    console.log('Theme applied:', theme);
  }, [theme]);

  // Update theme when settings change (only after loading is complete)
  useEffect(() => {
    if (!settingsLoading) {
      const newTheme = settings.dark_mode ? 'dark' : 'light';
      console.log('Theme hook: updating theme to', newTheme, 'based on settings:', settings.dark_mode);
      console.log('Current theme state:', theme, 'New theme:', newTheme);
      if (theme !== newTheme) {
        setTheme(newTheme);
      }
    }
  }, [settings.dark_mode, settingsLoading, theme]);

  return { theme, setTheme };
}

