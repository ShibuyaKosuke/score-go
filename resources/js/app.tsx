import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { echo } from '@inertiajs/react/echo';
import { configureEcho } from '@laravel/echo-react';

import { applyAppearance } from './lib/appearance';

applyAppearance();

if (import.meta.env.VITE_REVERB_APP_KEY) {
    configureEcho({
        broadcaster: 'reverb',
        namespace: false,
    });
}

void createInertiaApp({
    serverHead: true,
    live: import.meta.env.VITE_REVERB_APP_KEY ? echo() : undefined,
    progress: {
        color: '#404040',
    },
});
