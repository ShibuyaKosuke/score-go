import { Music, Search, Upload } from 'lucide-react';
import { useState } from 'react';

import Pagination from '@/components/Pagination';
import SongList from '@/components/SongList';
import { Button, Heading, Input, Select, Text } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { useLiveQuery } from '@/lib/useLiveQuery';
import type { Paginated, Song } from '@/types';

type Props = { songs: Paginated<Song>; filters: { q: string; sort: string }; searched: boolean };

export default function Index({ songs, filters, searched }: Props) {
    const [q, setQ] = useState(filters.q);
    const [sort, setSort] = useState(filters.sort || 'popular');

    useLiveQuery({ q, sort: sort === 'popular' ? '' : sort }, ['songs', 'filters', 'searched']);

    return (
        <AppLayout title="曲を探す">
            <div className="mx-auto max-w-3xl">
                <Heading level={1} size="xl" className="mb-4">
                    曲を探す
                </Heading>

                <div className="mb-4 flex flex-wrap gap-2">
                    <div className="relative flex-1">
                        <Search size={16} className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-zinc-400" aria-hidden />
                        <Input
                            type="search"
                            value={q}
                            onChange={(e) => setQ(e.target.value)}
                            placeholder="曲名・アーティスト名（スペース区切りで絞り込み）"
                            aria-label="曲名・アーティスト名"
                            className="pl-9"
                        />
                    </div>
                    <Select value={sort} onChange={(e) => setSort(e.target.value)} className="w-32" aria-label="並び順">
                        <option value="popular">人気順</option>
                        <option value="new">新着順</option>
                    </Select>
                </div>

                <Text className="mb-2">{songs.total.toLocaleString()} 件</Text>
                <SongList songs={songs.data} />

                {searched && songs.total === 0 && (
                    <div className="mt-4 flex gap-3 rounded-lg border border-zinc-200 px-4 py-3 text-sm dark:border-zinc-700">
                        <Music size={18} className="mt-0.5 shrink-0" aria-hidden />
                        <div className="grid gap-2">
                            <div className="font-medium">「{filters.q}」のコード譜は見つかりませんでした</div>
                            <div className="text-zinc-500">曲の音声ファイルがあれば、コード進行と歌詞を聞き取って下書きを作れます。</div>
                            <div>
                                <Button size="sm" icon={Upload} href="/songs/from-audio">
                                    音声ファイルから作る
                                </Button>
                            </div>
                        </div>
                    </div>
                )}

                <Pagination links={songs.links} />
            </div>
        </AppLayout>
    );
}
