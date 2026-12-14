import { Link } from '@inertiajs/react';

import type { PageLink } from '@/types';

import { cx } from './ui';

const label = (text: string) => text.replace('&laquo; Previous', '‹ 前へ').replace('Next &raquo;', '次へ ›');

export default function Pagination({ links }: { links: PageLink[] }) {
    if (links.length <= 3) {
        return null;
    }

    return (
        <nav className="mt-6 flex flex-wrap items-center justify-center gap-1 text-sm" aria-label="ページ送り">
            {links.map((link, index) =>
                link.url ? (
                    <Link
                        key={index}
                        href={link.url}
                        preserveScroll={false}
                        className={cx(
                            'min-w-8 rounded-md px-2 py-1 text-center tabular-nums hover:bg-zinc-100 dark:hover:bg-zinc-700',
                            link.active && 'bg-zinc-800 font-semibold text-white hover:bg-zinc-800 dark:bg-white dark:text-zinc-800',
                        )}
                        aria-current={link.active ? 'page' : undefined}
                    >
                        {label(link.label)}
                    </Link>
                ) : (
                    <span key={index} className="px-2 py-1 text-zinc-400">
                        {label(link.label)}
                    </span>
                ),
            )}
        </nav>
    );
}
