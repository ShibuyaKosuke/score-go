import { useState } from 'react';

import SongList from '@/components/SongList';
import { Heading, Select, Text } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { useLiveQuery } from '@/lib/useLiveQuery';
import type { Artist, Song } from '@/types';

export default function Show({ artist, songs, sort: initial }: { artist: Artist; songs: Song[]; sort: string }) {
    const [sort, setSort] = useState(initial || 'popular');

    useLiveQuery({ sort: sort === 'popular' ? '' : sort }, ['songs', 'sort'], 0);

    return (
        <AppLayout title={`${artist.name} のコード譜一覧`}>
            <div className="mx-auto max-w-3xl">
                <Heading level={1} size="xl">
                    {artist.name}
                </Heading>
                {artist.name_kana && <Text>{artist.name_kana}</Text>}
                <div className="mt-4 mb-3 flex items-center justify-between">
                    <Text>{songs.length} 曲</Text>
                    <Select value={sort} onChange={(e) => setSort(e.target.value)} className="w-32 py-1" aria-label="並び順">
                        <option value="popular">人気順</option>
                        <option value="title">曲名順</option>
                    </Select>
                </div>
                <SongList songs={songs} showArtist={false} />
            </div>
        </AppLayout>
    );
}
