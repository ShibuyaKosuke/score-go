import { usePage } from '@inertiajs/react';

import type { SharedProps } from '@/types';

// 完了メッセージは inertia.Flash（flash.status）とセッションの status（props.status）のどちらでも届く...
export function useStatus(): string | null {
    const page = usePage<SharedProps>();
    const flashed = (page.flash as Record<string, unknown> | undefined)?.status;

    return typeof flashed === 'string' ? flashed : page.props.status;
}
