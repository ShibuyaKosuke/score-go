import { Link, router, usePoll } from '@inertiajs/react';
import { Music, Plus, RefreshCw } from 'lucide-react';
import { useEffect } from 'react';

import SongList from '@/components/SongList';
import { Button, Heading, Text } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Song } from '@/types';

type Analysis = {
    id: number;
    original_name: string;
    status: 'pending' | 'processing' | 'done' | 'failed';
    error: string | null;
    song: Song | null;
    can_retry: boolean;
    finished: boolean;
    duration_label: string | null;
    created_at: string;
};

type Props = { analyses: Analysis[]; running: boolean; mySongs: Song[]; favorites: Song[] };

const time = new Intl.DateTimeFormat('ja-JP', { timeZone: 'Asia/Tokyo', month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' });

export default function Dashboard({ analyses, running, mySongs, favorites }: Props) {
    // 解析中だけ 5 秒ごとに読み直す（通知の即時反映とは別に、画面の一覧を最新にするため）...
    const { start, stop } = usePoll(5000, { only: ['analyses', 'running', 'mySongs'] }, { autoStart: false });
    useEffect(() => {
        if (running) start();
        else stop();
    }, [running, start, stop]);

    return (
        <AppLayout title="マイページ">
            <div className="mx-auto max-w-4xl space-y-10">
                <section>
                    <div className="mb-3 flex items-center justify-between">
                        <Heading size="lg">投稿したコード譜</Heading>
                        <div className="flex gap-2">
                            <Button size="sm" icon={Music} href="/songs/from-audio">
                                音声から作る
                            </Button>
                            <Button size="sm" variant="primary" icon={Plus} href="/songs/create">
                                投稿する
                            </Button>
                        </div>
                    </div>
                    <SongList songs={mySongs} />
                </section>

                {analyses.length > 0 && (
                    <section>
                        <Heading size="lg" className="mb-3">
                            音声解析の履歴
                        </Heading>
                        <ul className="divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-700 dark:border-zinc-700">
                            {analyses.map((analysis) => (
                                <li key={analysis.id} className="flex flex-wrap items-center gap-x-3 gap-y-1 px-4 py-3 text-sm">
                                    <span className="min-w-0 flex-1 truncate">{analysis.original_name}</span>
                                    {!analysis.finished ? (
                                        <span className="flex items-center gap-1 text-zinc-500">
                                            <RefreshCw size={16} className="animate-spin" aria-hidden />
                                            {analysis.status === 'pending' ? '順番待ち' : '解析中'}
                                        </span>
                                    ) : analysis.status === 'failed' ? (
                                        <>
                                            <span className="text-red-600 dark:text-red-400">{analysis.error}</span>
                                            {analysis.can_retry && (
                                                <Button
                                                    size="xs"
                                                    icon={RefreshCw}
                                                    onClick={() => router.post(`/audio-analyses/${analysis.id}/retry`, {}, { preserveScroll: true })}
                                                >
                                                    再解析
                                                </Button>
                                            )}
                                        </>
                                    ) : analysis.song ? (
                                        <Link href={`/songs/${analysis.song.id}`} className="hover:underline">
                                            {analysis.song.title}
                                        </Link>
                                    ) : (
                                        <span className="text-zinc-500">解析済み</span>
                                    )}
                                    {analysis.duration_label && <span className="text-zinc-500 tabular-nums">解析 {analysis.duration_label}</span>}
                                    <span className="text-xs text-zinc-400 tabular-nums">{time.format(new Date(analysis.created_at))}</span>
                                </li>
                            ))}
                        </ul>
                        <Text className="mt-2 text-xs">解析の履歴は 1 日で消えます（下書きは残ります）。解析時間に順番待ちの時間は含みません。</Text>
                    </section>
                )}

                <section>
                    <Heading size="lg" className="mb-3">
                        お気に入り
                    </Heading>
                    <SongList songs={favorites} />
                </section>
            </div>
        </AppLayout>
    );
}
