import { Link } from '@inertiajs/react';

import Pagination from '@/components/Pagination';
import { Badge, Heading } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { formatDateTime } from '@/lib/format';
import type { Paginated, Revision, Song } from '@/types';

export default function History({ song, revisions }: { song: Song; revisions: Paginated<Revision> }) {
    return (
        <AppLayout title={`${song.title} の編集履歴`}>
            <div className="mx-auto max-w-4xl">
                <header className="mb-6">
                    <Heading level={1} size="xl">
                        「{song.title}」の編集履歴
                    </Heading>
                    <Link href={`/songs/${song.id}`} className="text-sm text-zinc-600 hover:underline dark:text-zinc-300">
                        {song.artist?.name} / コード譜に戻る
                    </Link>
                </header>

                <ul className="divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-700 dark:border-zinc-700">
                    {revisions.data.length === 0 && <li className="px-4 py-8 text-center text-sm text-zinc-500">履歴がありません。</li>}
                    {revisions.data.map((revision, i) => (
                        <li key={revision.id} className="flex flex-wrap items-center gap-x-4 gap-y-1 px-4 py-3">
                            <Link href={`/songs/${song.id}/revisions/${revision.number}`} className="w-16 shrink-0 font-semibold tabular-nums hover:underline">
                                第 {revision.number} 版
                            </Link>
                            <div className="min-w-0 flex-1">
                                <div className="truncate">{revision.summary ?? (revision.number === 1 ? '投稿' : '（メモなし）')}</div>
                                <div className="text-xs text-zinc-500">
                                    {revision.user?.name ?? '退会したユーザー'}・<time dateTime={revision.created_at}>{formatDateTime(revision.created_at)}</time>
                                </div>
                            </div>
                            {i === 0 && revisions.current_page === 1 && <Badge color="green">最新</Badge>}
                        </li>
                    ))}
                </ul>

                <Pagination links={revisions.links} />
            </div>
        </AppLayout>
    );
}
