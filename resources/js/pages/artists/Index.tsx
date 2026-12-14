import { Link } from '@inertiajs/react';
import { Search } from 'lucide-react';
import { useState } from 'react';

import Pagination from '@/components/Pagination';
import { Heading, Input, Text } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { useLiveQuery } from '@/lib/useLiveQuery';
import type { Artist, Paginated } from '@/types';

export default function Index({ artists, filters }: { artists: Paginated<Artist>; filters: { q: string } }) {
    const [q, setQ] = useState(filters.q);

    useLiveQuery({ q }, ['artists', 'filters']);

    return (
        <AppLayout title="アーティスト一覧">
            <div className="mx-auto max-w-4xl">
                <Heading level={1} size="xl" className="mb-4">
                    アーティスト
                </Heading>
                <div className="relative mb-4">
                    <Search size={16} className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-zinc-400" aria-hidden />
                    <Input type="search" value={q} onChange={(e) => setQ(e.target.value)} placeholder="アーティスト名" aria-label="アーティスト名" className="pl-9" />
                </div>
                <div className="grid gap-2 sm:grid-cols-2 md:grid-cols-3">
                    {artists.data.length === 0 && <Text>該当するアーティストがいません。</Text>}
                    {artists.data.map((artist) => (
                        <Link
                            key={artist.id}
                            href={`/artists/${artist.id}`}
                            className="flex items-center justify-between rounded-lg border border-zinc-200 px-4 py-3 hover:bg-zinc-50 dark:border-zinc-700 dark:hover:bg-zinc-700"
                        >
                            <span className="truncate font-medium">{artist.name}</span>
                            <span className="text-xs text-zinc-500">{artist.songs_count} 曲</span>
                        </Link>
                    ))}
                </div>
                <Pagination links={artists.links} />
            </div>
        </AppLayout>
    );
}
