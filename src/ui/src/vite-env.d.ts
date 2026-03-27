/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API_BASE_URL?: string;
  /** From `.env`: dev | stg | prod (requires vite `envPrefix` including CARAVELA_) */
  readonly CARAVELA_ENV?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
