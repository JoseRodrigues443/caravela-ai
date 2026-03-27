// Configuration for Caravela AI Frontend

export type AppMode = 'dev' | 'stg' | 'prod';

function normalizeAppMode(v: string | undefined): AppMode {
  const lower = (v || '').toLowerCase();
  if (lower === 'dev' || lower === 'stg' || lower === 'prod') return lower;
  return 'prod';
}

/**
 * Deployment tier from local `.env`: `CARAVELA_ENV=dev|stg|prod`.
 * When unset, dev server defaults to `dev`, production build to `prod`.
 */
export function getAppMode(): AppMode {
  const raw = import.meta.env.CARAVELA_ENV as string | undefined;
  if (raw !== undefined && raw !== '') {
    return normalizeAppMode(raw);
  }
  if (import.meta.env.DEV) return 'dev';
  return 'prod';
}

export const config = {
  apiBaseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8765',
  apiDefaultLimit: 50,
  apiDefaultOffset: 0,
  refreshInterval: 30000, // 30 seconds
};

export default config;

