import { router } from '@inertiajs/react';
import { useEffect, useRef } from 'react';

// 入力に合わせて URL のクエリを書き換え、一覧だけを読み直す（Livewire の wire:model.live 相当）...
export function useLiveQuery(params: Record<string, string>, only: string[], wait = 300) {
    const first = useRef(true);
    const key = JSON.stringify(params);

    useEffect(() => {
        if (first.current) {
            first.current = false;
            return;
        }

        const timer = setTimeout(() => {
            const query = Object.fromEntries(Object.entries(params).filter(([, v]) => v !== ''));
            router.get(window.location.pathname, query, { preserveState: true, preserveScroll: true, replace: true, only });
        }, wait);

        return () => clearTimeout(timer);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [key]);
}
