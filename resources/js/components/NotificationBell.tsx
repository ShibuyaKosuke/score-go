import { router, usePage } from '@inertiajs/react';
import { Bell } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import type { SharedProps } from '@/types';

import Dropdown, { MenuSeparator } from './Dropdown';
import { cx } from './ui';

export type AppNotification = {
    id: string;
    message: string;
    status: string;
    url: string;
    read: boolean;
    created_at: string;
};

const ago = (iso: string) => {
    const seconds = Math.max(0, (Date.now() - new Date(iso).getTime()) / 1000);
    if (seconds < 60) return 'たった今';
    if (seconds < 3600) return `${Math.floor(seconds / 60)}分前`;
    if (seconds < 86400) return `${Math.floor(seconds / 3600)}時間前`;
    return `${Math.floor(seconds / 86400)}日前`;
};

// ナビの🔔。音声解析が終わると Reverb 経由で notifications プロップが更新され、その場で未読数が増える...
export default function NotificationBell() {
    const { notifications } = usePage<SharedProps & { notifications: AppNotification[] }>().props;
    const unread = notifications.filter((n) => !n.read).length;
    const [flash, setFlash] = useState<string | null>(null);
    const seen = useRef(new Set(notifications.map((n) => n.id)));

    useEffect(() => {
        const fresh = notifications.find((n) => !seen.current.has(n.id));
        notifications.forEach((n) => seen.current.add(n.id));
        if (!fresh) return;

        setFlash(fresh.message);
        const timer = setTimeout(() => setFlash(null), 6000);

        return () => clearTimeout(timer);
    }, [notifications]);

    return (
        <div className="relative mr-2 flex items-center">
            <Dropdown
                className="w-80 max-w-[calc(100vw-2rem)]"
                trigger={({ toggle }) => (
                    <button
                        type="button"
                        onClick={toggle}
                        className="relative rounded-lg p-1.5 text-zinc-600 hover:bg-zinc-100 dark:text-zinc-300 dark:hover:bg-zinc-700"
                        aria-label={`通知${unread ? `（未読 ${unread} 件）` : ''}`}
                    >
                        <Bell size={20} aria-hidden />
                        {unread > 0 && (
                            <span className="absolute -top-0.5 -right-0.5 min-w-4 rounded-full bg-red-500 px-1 text-center text-[10px] leading-4 font-bold text-white">
                                {unread > 9 ? '9+' : unread}
                            </span>
                        )}
                    </button>
                )}
            >
                {(close) => (
                    <>
                        <div className="flex items-center justify-between px-2 py-1.5">
                            <span className="text-sm font-semibold">通知</span>
                            {unread > 0 && (
                                <button
                                    type="button"
                                    className="text-xs text-zinc-500 hover:underline"
                                    onClick={() => router.delete('/notifications', { preserveScroll: true, onSuccess: () => setFlash(null) })}
                                >
                                    すべて既読にする
                                </button>
                            )}
                        </div>
                        <MenuSeparator />
                        {notifications.length === 0 && <div className="px-2 py-4 text-center text-sm text-zinc-500">通知はありません</div>}
                        {notifications.map((n) => (
                            <button
                                key={n.id}
                                type="button"
                                className="w-full rounded-md px-2 py-2 text-left hover:bg-zinc-100 dark:hover:bg-zinc-700"
                                onClick={() => {
                                    close();
                                    router.post(`/notifications/${n.id}/read`);
                                }}
                            >
                                <div className={cx('text-sm', n.read ? 'text-zinc-500' : 'font-semibold')}>
                                    {n.status === 'failed' && <span className="text-red-600 dark:text-red-400">⚠ </span>}
                                    {n.message}
                                </div>
                                <div className="text-xs text-zinc-500">{ago(n.created_at)}</div>
                            </button>
                        ))}
                    </>
                )}
            </Dropdown>

            {flash && (
                <div
                    role="status"
                    className="absolute top-full right-0 z-50 mt-2 w-72 rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm shadow-lg dark:border-zinc-600 dark:bg-zinc-800"
                >
                    🔔 {flash}
                </div>
            )}
        </div>
    );
}
