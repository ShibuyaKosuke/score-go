import { Link, router, useForm, usePage } from '@inertiajs/react';
import { ChevronDown, ChevronLeft, ChevronUp, GripVertical, PencilLine, Play, Plus, Search, Trash2, X } from 'lucide-react';
import { useState } from 'react';

import { Badge, Button, Field, Heading, Input, Text } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { useLiveQuery } from '@/lib/useLiveQuery';
import type { Song } from '@/types';

import { formatPerformedOn, type Setlist } from './Index';

type Entry = Song & { viewable: boolean };
type Props = { setlist: Setlist; songs: Entry[]; q: string; searched: boolean; results: Song[]; first: number | null };

export default function Show({ setlist, songs, q: initialQ, searched, results, first }: Props) {
    const [editing, setEditing] = useState(false);
    const [q, setQ] = useState(initialQ);
    const [dragging, setDragging] = useState<number | null>(null);
    const notice = (usePage().flash as Record<string, unknown> | undefined)?.setlistNotice;
    const base = `/setlists/${setlist.id}/songs`;
    const options = { preserveScroll: true, preserveState: true };

    useLiveQuery({ q }, ['results', 'searched', 'q']);

    const move = (songId: number, position: number) => router.put(`${base}/${songId}`, { position }, options);

    return (
        <AppLayout title={`${setlist.name} / セットリスト`}>
            <div className="mx-auto max-w-3xl space-y-6">
                <Link href="/setlists" className="inline-flex items-center gap-1 text-sm text-zinc-500 hover:underline">
                    <ChevronLeft size={16} aria-hidden /> セットリスト
                </Link>

                {editing ? (
                    <EditForm setlist={setlist} onDone={() => setEditing(false)} />
                ) : (
                    <header className="flex flex-wrap items-start justify-between gap-3">
                        <div>
                            <Heading level={1} size="xl">
                                {setlist.name}
                            </Heading>
                            <Text className="mt-1 tabular-nums">
                                {setlist.performed_on && `${formatPerformedOn(setlist.performed_on)} ・ `}
                                {songs.length} 曲
                            </Text>
                        </div>
                        <div className="flex gap-2">
                            {first && (
                                <Button size="sm" variant="primary" icon={Play} href={`/songs/${first}?setlist=${setlist.id}`}>
                                    1 曲目から開く
                                </Button>
                            )}
                            <Button size="sm" icon={PencilLine} onClick={() => setEditing(true)}>
                                名前・日付
                            </Button>
                            <Button
                                size="sm"
                                variant="danger"
                                icon={Trash2}
                                aria-label="削除"
                                onClick={() => {
                                    if (confirm('このセットリストを削除しますか？（曲そのものは消えません）')) router.delete(`/setlists/${setlist.id}`);
                                }}
                            />
                        </div>
                    </header>
                )}

                <ol className="divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-700 dark:border-zinc-700">
                    {songs.length === 0 && (
                        <li className="px-4 py-8 text-center text-sm text-zinc-500">曲がまだありません。下の検索か、曲のページの「セットリスト」ボタンから追加できます。</li>
                    )}
                    {songs.map((song, index) => (
                        <li
                            key={song.id}
                            draggable
                            onDragStart={() => setDragging(song.id)}
                            onDragEnd={() => setDragging(null)}
                            onDragOver={(e) => e.preventDefault()}
                            onDrop={(e) => {
                                e.preventDefault();
                                if (dragging !== null && dragging !== song.id) move(dragging, index);
                                setDragging(null);
                            }}
                            className={`flex items-center gap-3 bg-white px-3 py-2 dark:bg-zinc-800 ${dragging === song.id ? 'opacity-50' : ''}`}
                        >
                            <span className="cursor-grab text-zinc-400" aria-label="ドラッグで並べ替え">
                                <GripVertical size={18} aria-hidden />
                            </span>
                            <span className="w-6 shrink-0 text-right font-bold text-zinc-400 tabular-nums">{index + 1}</span>
                            <div className="min-w-0 flex-1">
                                {song.viewable ? (
                                    <Link href={`/songs/${song.id}?setlist=${setlist.id}`} className="block truncate font-medium hover:underline">
                                        {song.title}
                                    </Link>
                                ) : (
                                    <span className="block truncate font-medium text-zinc-400">{song.title}</span>
                                )}
                                <span className="block truncate text-sm text-zinc-500">{song.artist?.name}</span>
                            </div>
                            {!song.viewable && <Badge color="zinc">非公開になりました</Badge>}
                            <div className="flex shrink-0">
                                <Button size="xs" variant="ghost" icon={ChevronUp} disabled={index === 0} onClick={() => move(song.id, index - 1)} aria-label="上へ" />
                                <Button
                                    size="xs"
                                    variant="ghost"
                                    icon={ChevronDown}
                                    disabled={index === songs.length - 1}
                                    onClick={() => move(song.id, index + 1)}
                                    aria-label="下へ"
                                />
                                <Button size="xs" variant="ghost" icon={X} onClick={() => router.delete(`${base}/${song.id}`, options)} aria-label="外す" />
                            </div>
                        </li>
                    ))}
                </ol>

                <section>
                    <Heading size="lg" className="mb-2">
                        曲を追加
                    </Heading>
                    <div className="relative">
                        <Search size={16} className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-zinc-400" aria-hidden />
                        <Input value={q} onChange={(e) => setQ(e.target.value)} placeholder="曲名・アーティスト名" aria-label="追加する曲を検索" className="pl-9" />
                    </div>
                    {typeof notice === 'string' && notice.includes('曲まで') && <Text className="mt-1 text-sm text-red-600 dark:text-red-400">{notice}</Text>}

                    {searched && (
                        <ul className="mt-2 divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-700 dark:border-zinc-700">
                            {results.length === 0 && <li className="px-4 py-6 text-center text-sm text-zinc-500">見つかりませんでした。</li>}
                            {results.map((result) => (
                                <li key={result.id} className="flex items-center gap-3 px-4 py-2">
                                    <div className="min-w-0 flex-1">
                                        <span className="block truncate font-medium">{result.title}</span>
                                        <span className="block truncate text-sm text-zinc-500">{result.artist?.name}</span>
                                    </div>
                                    {!result.is_published && <Badge color="amber">下書き</Badge>}
                                    <Button size="xs" icon={Plus} onClick={() => router.post(base, { song_id: result.id }, options)}>
                                        追加
                                    </Button>
                                </li>
                            ))}
                        </ul>
                    )}
                </section>
            </div>
        </AppLayout>
    );
}

function EditForm({ setlist, onDone }: { setlist: Setlist; onDone: () => void }) {
    const form = useForm({ name: setlist.name, performed_on: setlist.performed_on?.slice(0, 10) ?? '' });

    return (
        <form
            className="flex flex-wrap items-end gap-2"
            onSubmit={(e) => {
                e.preventDefault();
                form.transform((d) => ({ ...d, performed_on: d.performed_on || null }));
                form.put(`/setlists/${setlist.id}`, { preserveScroll: true, onSuccess: onDone });
            }}
        >
            <Field label="セットリスト名" htmlFor="name" error={form.errors.name} className="min-w-48 flex-1">
                <Input id="name" value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} />
            </Field>
            <Field label="演奏日（任意）" htmlFor="performed_on" error={form.errors.performed_on} className="w-44">
                <Input id="performed_on" type="date" value={form.data.performed_on} onChange={(e) => form.setData('performed_on', e.target.value)} />
            </Field>
            <Button type="submit" variant="primary" disabled={form.processing}>
                保存
            </Button>
            <Button variant="ghost" onClick={onDone}>
                やめる
            </Button>
        </form>
    );
}
