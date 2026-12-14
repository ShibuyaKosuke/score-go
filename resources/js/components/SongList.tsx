import { Link } from '@inertiajs/react';

import type { Song } from '@/types';

import { Badge } from './ui';

export default function SongList({
    songs,
    showArtist = true,
    rankOffset = null,
}: {
    songs: Song[];
    showArtist?: boolean;
    rankOffset?: number | null;
}) {
    return (
        <ul className="divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-700 dark:border-zinc-700">
            {songs.length === 0 && <li className="px-4 py-8 text-center text-sm text-zinc-500">曲がありません。</li>}
            {songs.map((song, index) => (
                <li key={song.id} className="flex items-center gap-3 px-4 py-3">
                    {rankOffset !== null && (
                        <span className="w-7 shrink-0 text-right text-lg font-bold text-zinc-400 tabular-nums">
                            {rankOffset + index + 1}
                        </span>
                    )}
                    <div className="min-w-0 flex-1">
                        <Link href={`/songs/${song.id}`} className="block truncate font-medium hover:underline">
                            {song.title}
                        </Link>
                        {showArtist && song.artist && (
                            <Link href={`/artists/${song.artist_id}`} className="block truncate text-sm text-zinc-500 hover:underline">
                                {song.artist.name}
                            </Link>
                        )}
                    </div>
                    {!song.is_published && <Badge color="amber">下書き</Badge>}
                    <span className="shrink-0 text-xs text-zinc-500 tabular-nums">{song.views.toLocaleString()} 回</span>
                </li>
            ))}
        </ul>
    );
}
