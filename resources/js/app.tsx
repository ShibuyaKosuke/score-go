import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { echo } from '@inertiajs/react/echo';
import { configureEcho } from '@laravel/echo-react';

import { applyAppearance } from './lib/appearance';

applyAppearance();

if (import.meta.env.VITE_REVERB_APP_KEY) {
    // 依存の事前バンドルでは import.meta.env が置き換わらず既定値が空になるので、明示して渡す...
    const scheme = import.meta.env.VITE_REVERB_SCHEME ?? 'https';
    const port = Number(import.meta.env.VITE_REVERB_PORT ?? (scheme === 'https' ? 443 : 80));
    configureEcho({
        broadcaster: 'reverb',
        namespace: false,
        key: import.meta.env.VITE_REVERB_APP_KEY,
        wsHost: import.meta.env.VITE_REVERB_HOST,
        wsPort: port,
        wssPort: port,
        forceTLS: scheme === 'https',
        enabledTransports: ['ws', 'wss'],
    });
}

void createInertiaApp({
    serverHead: true,
    live: import.meta.env.VITE_REVERB_APP_KEY ? echo() : undefined,
    progress: {
        color: '#404040',
    },
});
