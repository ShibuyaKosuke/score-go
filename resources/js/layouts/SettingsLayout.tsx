import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Heading, Text, cx } from '@/components/ui';

import AppLayout from './AppLayout';

const items = [
    { label: 'プロフィール', href: '/settings/profile' },
    { label: 'パスワード', href: '/settings/password' },
    { label: '外観', href: '/settings/appearance' },
];

export default function SettingsLayout({
    title,
    description,
    children,
}: {
    title: string;
    description?: string;
    children: ReactNode;
}) {
    const { url } = usePage();

    return (
        <AppLayout title={title}>
            <Heading level={1} size="xl">
                設定
            </Heading>
            <Text className="mt-1 mb-6">プロフィールとアカウントの設定</Text>
            <hr className="mb-6 border-zinc-200 dark:border-zinc-700" />

            <div className="flex items-start gap-8 max-md:flex-col">
                <nav className="grid w-full gap-1 md:w-[220px]">
                    {items.map((item) => (
                        <Link
                            key={item.href}
                            href={item.href}
                            className={cx(
                                'rounded-md px-3 py-1.5 text-sm hover:bg-zinc-100 dark:hover:bg-zinc-700',
                                url.startsWith(item.href) && 'bg-zinc-100 font-medium dark:bg-zinc-700',
                            )}
                        >
                            {item.label}
                        </Link>
                    ))}
                </nav>

                <div className="w-full max-w-lg flex-1">
                    <Heading>{title}</Heading>
                    {description && <Text className="mt-1">{description}</Text>}
                    <div className="mt-5 grid gap-6">{children}</div>
                </div>
            </div>
        </AppLayout>
    );
}
