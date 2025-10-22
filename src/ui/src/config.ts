// Configuration for Caravela AI Frontend

export const config = {
  apiBaseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8765',
  apiDefaultLimit: 50,
  apiDefaultOffset: 0,
  refreshInterval: 30000, // 30 seconds
};

export default config;

