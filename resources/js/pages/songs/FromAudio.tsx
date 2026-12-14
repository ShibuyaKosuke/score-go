import { Link, router, usePage, usePoll } from '@inertiajs/react';
import { PencilLine, RefreshCw } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import Modal from '@/components/Modal';
import { Badge, Button, Heading, Text } from '@/components/ui';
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
};

type Duplicate = { index: number; name: string; songs: { id: number; title: string; artist: string; published: boolean }[] };

type Props = { analyses: Analysis[]; running: boolean; maxFiles: number; dailyLimit: number; unknown: string };

export default function FromAudio({ analyses, running, maxFiles, dailyLimit, unknown }: Props) {
    const page = usePage();
    const errors = page.props.errors as Record<string, string>;
    const duplicates = ((page.flash as Record<string, unknown> | undefined)?.duplicates as Duplicate[] | undefined) ?? [];
    const [files, setFiles] = useState<File[]>([]);
    const [uploading, setUploading] = useState(false);
    const [confirming, setConfirming] = useState(false);
    const input = useRef<HTMLInputElement>(null);

    const { start, stop } = usePoll(5000, { only: ['analyses', 'running'] }, { autoStart: false });
    useEffect(() => {
        if (running) start();
        else stop();
    }, [running, start, stop]);

    useEffect(() => setConfirming(duplicates.length > 0), [duplicates]);

    const upload = (audios: File[], check: boolean) => {
        if (audios.length === 0) return finish();
        router.post(
            '/songs/from-audio',
            { audios, check },
            {
                forceFormData: true,
                preserveScroll: true,
                onStart: () => setUploading(true),
                onFinish: () => setUploading(false),
                onSuccess: (p) => {
                    const pending = (p.flash as Record<string, unknown> | undefined)?.duplicates;
                    if (!pending) finish();
                },
                onError: () => finish(),
            },
        );
    };

    // 選んだファイルを手放す。確認待ちの間はブラウザに残しておき、選ばれた分だけ送り直す...
    const finish = () => {
        setFiles([]);
        setConfirming(false);
        if (input.current) input.current.value = '';
    };

    const skip = new Set(duplicates.map((d) => d.index));

    return (
        <AppLayout title="音声から下書きを作る">
            <div className="mx-auto max-w-3xl space-y-8">
                <div>
                    <Heading level={1} size="xl">
                        音声から下書きを作る（ベータ）
                    </Heading>
                    <Text className="mt-2">
                        音声ファイルを選ぶだけで、コード進行・キー・BPM・歌詞を解析して下書き（非公開）のコード譜を作ります。
                        解析はサーバーで進むので、アップロードが終わればこの画面を閉じても大丈夫です。できた下書きはマイページにも並びます。
                    </Text>
                    <Text className="mt-2 text-xs">
                        mp3・m4a・wav など（1 ファイル 30MB・一度に {maxFiles} ファイルまで、1 日 {dailyLimit} 回まで）。
                        曲名・アーティストは音声のタグから入れます（無ければファイル名と「{unknown}」）。歌詞は自動で聞き取り、歌のある所は歌詞にコードを乗せます（聞き違いがあります）。
                        自動解析なので間違いを含みます。公開する前に必ず確認して直してください。音声は解析に成功するとすぐに削除します（サーバーの都合で失敗したときは、再解析できるよう
                        1 日だけ残します）。
                    </Text>
                </div>

                <div className="rounded-lg border border-dashed border-zinc-300 p-6 dark:border-zinc-600">
                    <input
                        ref={input}
                        type="file"
                        multiple
                        accept="audio/*,.m4a"
                        className="text-sm"
                        aria-label="音声ファイル"
                        disabled={uploading}
                        onChange={(e) => {
                            const chosen = [...(e.target.files ?? [])];
                            setFiles(chosen);
                            upload(chosen, true);
                        }}
                    />
                    {uploading && <div className="mt-2 text-sm text-zinc-500">アップロード中…（終わるまで画面を閉じないでください）</div>}
                    {Object.entries(errors)
                        .filter(([key]) => key.startsWith('audios'))
                        .map(([key, message]) => (
                            <p key={key} className="mt-2 text-sm text-red-600 dark:text-red-400">
                                {message}
                            </p>
                        ))}
                </div>

                <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-zinc-200 px-4 py-3 dark:border-zinc-700">
                    <Text>音声ファイルが無いとき・コード譜を自分で書くときは、こちらから投稿できます。</Text>
                    <Button size="sm" icon={PencilLine} href="/songs/create">
                        コード譜を投稿
                    </Button>
                </div>

                <section>
                    <Heading size="lg" className="mb-3">
                        解析状況
                    </Heading>
                    <ul className="divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-700 dark:border-zinc-700">
                        {analyses.length === 0 && <li className="px-4 py-8 text-center text-zinc-500">まだありません。</li>}
                        {analyses.map((analysis) => (
                            <li key={analysis.id} className="flex flex-wrap items-center gap-3 px-4 py-3 text-sm">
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
                                    <>
                                        <Badge color="amber">下書き</Badge>
                                        <Link href={`/songs/${analysis.song.id}`} className="hover:underline">
                                            {analysis.song.title}
                                        </Link>
                                        <Button size="xs" icon={PencilLine} href={`/songs/${analysis.song.id}/edit`}>
                                            編集
                                        </Button>
                                    </>
                                ) : (
                                    <span className="text-zinc-500">下書きは削除されました</span>
                                )}
                            </li>
                        ))}
                    </ul>
                    <Text className="mt-2 text-xs">解析状況は 1 日で消えます（下書きは残ります）。</Text>
                </section>

                <Modal open={confirming} onClose={finish} className="max-w-lg">
                    <div className="space-y-4">
                        <Heading size="lg">すでに登録されている曲があります</Heading>
                        <ul className="space-y-3 text-sm">
                            {duplicates.map((duplicate) => (
                                <li key={duplicate.index}>
                                    <div className="font-medium">{duplicate.name}</div>
                                    {duplicate.songs.map((song) => (
                                        <div key={song.id} className="mt-1 flex items-center gap-2 text-zinc-600 dark:text-zinc-300">
                                            <span>→</span>
                                            <a href={`/songs/${song.id}`} target="_blank" rel="noreferrer" className="underline">
                                                {song.title} / {song.artist}
                                            </a>
                                            {!song.published && <Badge color="amber">あなたの下書き</Badge>}
                                        </div>
                                    ))}
                                </li>
                            ))}
                        </ul>
                        <Text className="text-sm">既存のコード譜を直す場合は、リンク先の「編集」から直せます。</Text>
                        <div className="flex flex-wrap justify-end gap-2">
                            <Button variant="ghost" onClick={finish}>
                                やめる
                            </Button>
                            <Button onClick={() => upload(files, false)} disabled={uploading}>
                                すべて作る
                            </Button>
                            {duplicates.length < files.length && (
                                <Button variant="primary" onClick={() => upload(files.filter((_, i) => !skip.has(i)), false)} disabled={uploading}>
                                    登録済みを除いて作る
                                </Button>
                            )}
                        </div>
                    </div>
                </Modal>
            </div>
        </AppLayout>
    );
}
