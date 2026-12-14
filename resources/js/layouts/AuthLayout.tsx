import { Head, Link, usePage } from '@inertiajs/react';
import { Music } from 'lucide-react';
import type { ReactNode } from 'react';

import { Callout } from '@/components/ui';
import { useStatus } from '@/lib/status';
import type { SharedProps } from '@/types';

export default function AuthLayout({
    title,
    description,
    children,
}: {
    title: string;
    description?: string;
    children: ReactNode;
}) {
    const { name } = usePage<SharedProps>().props;
    const status = useStatus();

    return (
        <div className="flex min-h-svh flex-col items-center justify-center gap-6 bg-white p-6 text-zinc-800 md:p-10 dark:bg-zinc-900 dark:text-zinc-100">
            <Head title={`${title} | ${name}`} />
            <div className="flex w-full max-w-sm flex-col gap-6">
                <Link href="/" className="flex flex-col items-center gap-2 font-medium">
                    <span className="flex size-10 items-center justify-center rounded-md bg-zinc-800 text-white dark:bg-white dark:text-zinc-800">
                        <Music size={22} aria-hidden />
                    </span>
                    <span className="sr-only">{name}</span>
                </Link>
                <div className="flex flex-col items-center gap-2 text-center">
                    <h1 className="text-xl font-semibold">{title}</h1>
                    {description && <p className="text-sm text-zinc-500">{description}</p>}
                </div>
                {status && <Callout variant="success" heading={status} />}
                {children}
            </div>
        </div>
    );
}
