// Varsayılan: gerçek Go API. Demo modu için .env.local: VITE_USE_MOCK=true
export const USE_MOCK = import.meta.env.VITE_USE_MOCK === 'true'
