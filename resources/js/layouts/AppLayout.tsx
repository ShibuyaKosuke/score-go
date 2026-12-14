import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    CheckCircle,
    ListMusic,
    LogOut,
    Menu,
    Music,
    PencilLine,
    Search,
    Settings,
    ShieldCheck,
    Trophy,
    Users,
    X,
    type LucideIcon,
} from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';

import AppLogo from '@/components/AppLogo';
import Dropdown, { MenuSeparator, menuItem } from '@/components/Dropdown';
import NotificationBell from '@/components/NotificationBell';
import { Button, Callout, Input, cx } from '@/components/ui';
import { useStatus } from '@/lib/status';
import type { SharedProps } from '@/types';

type NavItem = { label: string; href: string; icon: LucideIcon; active: (url: string) => boolean };

const nav: NavItem[] = [
    { label: '曲を探す', href: '/songs', icon: Search, active: (url) => url === '/songs' || url.startsWith('/songs?') },
    { label: 'アーティスト', href: '/artists', icon: Users, active: (url) => url.startsWith('/artists') },
    { label: 'ランキング', href: '/ranking', icon: Trophy, active: (url) => url.startsWith('/ranking') },
    {
        label: '投稿する',
        href: '/songs/from-audio',
        icon: PencilLine,
        active: (url) => url.startsWith('/songs/from-audio') || url.startsWith('/songs/create'),
    },
];

function SearchBox({ className, size = 'sm' }: { className?: string; size?: 'sm' | 'md' }) {
    const query = typeof window === 'undefined' ? '' : (new URLSearchParams(window.location.search).get('q') ?? '');

    return (
        <form
            className={cx('relative', className)}
            onSubmit={(event) => {
                event.preventDefault();
                const q = new FormData(event.currentTarget).get('q');
                router.get('/songs', q ? { q: String(q) } : {});
            }}
        >
            <Search size={16} className="pointer-events-none absolute top-1/2 left-2.5 -translate-y-1/2 text-zinc-400" aria-hidden />
            <Input
                key={query}
                type="search"
                name="q"
                defaultValue={query}
                placeholder="曲名・アーティスト名"
                aria-label="曲名・アーティスト名で検索"
                className={cx('pl-8', size === 'sm' && 'py-1.5')}
            />
        </form>
    );
}

export default function AppLayout({ title, children }: { title?: string; children: ReactNode }) {
    const { props, url } = usePage<SharedProps>();
    const user = props.auth.user;
    const status = useStatus();
    const [sidebar, setSidebar] = useState(false);

    useEffect(() => router.on('navigate', () => setSidebar(false)), []);

    return (
        <div className="min-h-screen bg-white text-zinc-800 dark:bg-zinc-800 dark:text-zinc-100">
            <Head title={title ? `${title} | ${props.name}` : `${props.name} - コード譜共有サイト`} />

            <header className="border-b border-zinc-200 bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900">
                <div className="mx-auto flex h-14 max-w-7xl items-center px-4 lg:px-8">
                    <button
                        type="button"
                        className="mr-2 rounded-md p-1.5 hover:bg-zinc-100 lg:hidden dark:hover:bg-zinc-700"
                        onClick={() => setSidebar(true)}
                        aria-label="メニューを開く"
                    >
                        <Menu size={20} aria-hidden />
                    </button>

                    <Link href="/" className="mr-5 flex items-center gap-2">
                        <AppLogo name={props.name} />
                    </Link>

                    <nav className="-mb-px flex h-full items-stretch max-lg:hidden">
                        {nav.map((item) => (
                            <Link
                                key={item.href}
                                href={item.href}
                                className={cx(
                                    'flex items-center gap-1.5 border-b-2 px-3 text-sm font-medium',
                                    item.active(url)
                                        ? 'border-zinc-800 text-zinc-900 dark:border-white dark:text-white'
                                        : 'border-transparent text-zinc-500 hover:text-zinc-800 dark:text-zinc-400 dark:hover:text-white',
                                )}
                                aria-current={item.active(url) ? 'page' : undefined}
                            >
                                <item.icon size={16} aria-hidden />
                                {item.label}
                            </Link>
                        ))}
                    </nav>

                    <div className="flex-1" />

                    <SearchBox className="mr-3 w-56 max-md:hidden" />

                    {user ? (
                        <>
                            <NotificationBell />
                            <Dropdown
                                trigger={({ toggle }) => (
                                    <button
                                        type="button"
                                        onClick={toggle}
                                        className="flex size-8 items-center justify-center rounded-lg bg-zinc-200 text-sm font-semibold dark:bg-zinc-700"
                                        aria-label="アカウントメニュー"
                                    >
                                        {initials(user.name)}
                                    </button>
                                )}
                            >
                                <div className="px-2 py-1.5 text-sm">
                                    <div className="truncate font-semibold">{user.name}</div>
                                    <div className="truncate text-xs text-zinc-500">{user.email}</div>
                                </div>
                                <MenuSeparator />
                                <Link href="/dashboard" className={menuItem}>
                                    <Music size={16} aria-hidden />
                                    マイページ
                                </Link>
                                <Link href="/setlists" className={menuItem}>
                                    <ListMusic size={16} aria-hidden />
                                    セットリスト
                                </Link>
                                <Link href="/settings/profile" className={menuItem}>
                                    <Settings size={16} aria-hidden />
                                    設定
                                </Link>
                                {user.is_admin && (
                                    <Link href="/admin" className={menuItem}>
                                        <ShieldCheck size={16} aria-hidden />
                                        管理画面
                                    </Link>
                                )}
                                <MenuSeparator />
                                <Link href="/logout" method="post" as="button" className={menuItem}>
                                    <LogOut size={16} aria-hidden />
                                    ログアウト
                                </Link>
                            </Dropdown>
                        </>
                    ) : (
                        <>
                            <Button size="sm" variant="ghost" href="/login">
                                ログイン
                            </Button>
                            <Button size="sm" variant="primary" href="/register" className="ml-2 max-sm:hidden">
                                新規登録
                            </Button>
                        </>
                    )}
                </div>
            </header>

            {sidebar && (
                <div className="fixed inset-0 z-40 lg:hidden">
                    <div className="absolute inset-0 bg-black/40" onClick={() => setSidebar(false)} aria-hidden />
                    <aside className="absolute inset-y-0 left-0 flex w-72 flex-col gap-4 border-r border-zinc-200 bg-zinc-50 p-4 dark:border-zinc-700 dark:bg-zinc-900">
                        <div className="flex items-center justify-between">
                            <Link href="/" className="flex items-center gap-2">
                                <AppLogo name={props.name} />
                            </Link>
                            <button type="button" onClick={() => setSidebar(false)} aria-label="メニューを閉じる">
                                <X size={20} aria-hidden />
                            </button>
                        </div>
                        <SearchBox size="md" />
                        <nav className="grid gap-1">
                            {[
                                ...nav,
                                ...(user
                                    ? [
                                          { label: 'マイページ', href: '/dashboard', icon: Music },
                                          { label: 'セットリスト', href: '/setlists', icon: ListMusic },
                                          ...(user.is_admin ? [{ label: '管理画面', href: '/admin', icon: ShieldCheck }] : []),
                                      ]
                                    : []),
                            ].map((item) => (
                                <Link key={item.href} href={item.href} className={menuItem}>
                                    <item.icon size={16} aria-hidden />
                                    {item.label}
                                </Link>
                            ))}
                        </nav>
                    </aside>
                </div>
            )}

            <main className="mx-auto max-w-7xl px-4 py-6 lg:px-8">
                {status && <Callout variant="success" icon={CheckCircle} heading={status} className="mb-4" />}
                {children}
            </main>
        </div>
    );
}

function initials(name: string) {
    return name
        .split(' ')
        .map((part) => part.slice(0, 1))
        .join('');
}
