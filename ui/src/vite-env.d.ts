/// <reference types="vite/client" />

declare module "*.css";

interface ImportMetaEnv {
	readonly VITE_IM_CORE_BASE_URL?: string;
}

interface ImportMeta {
	readonly env: ImportMetaEnv;
}
