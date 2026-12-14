import { Link, router } from '@inertiajs/react';
import { ChevronsUpDown, Undo2 } from 'lucide-react';
import { useState } from 'react';

import ChordSheet from '@/components/ChordSheet';
import { Badge, Button, Heading, cx } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { formatDateTime } from '@/lib/format';
import type { Revision as RevisionType, Song } from '@/types';
import type { Block } from '@/types/chordpro';

type DiffRow = { type: 'same' | 'added' | 'removed'; line: string } | { type: 'skipped'; lines: string[] };

type Props = {
    song: Song;
    revision: RevisionType;
    previous: RevisionType | null;
    isLatest: boolean;
    canUpdate: boolean;
    changes: { label: string; old: string; new: string }[];
    diff: DiffRow[];
    blocks: Block[];
};

const marks = { added: '+', removed: '-', same: ' ' } as const;

export default function Revision({ song, revision, previous, isLatest, canUpdate, changes, diff, blocks }: Props) {
    const [tab, setTab] = useState<'diff' | 'sheet'>('diff');
    const tabs = { diff: previous ? `第 ${previous.number} 版からの変更` : '変更', sheet: 'この版のコード譜' };

    return (
        <AppLayout title={`${song.title} 第 ${revision.number} 版`}>
            <div className="mx-auto max-w-4xl">
                <header className="mb-4 flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <Heading level={1} size="xl">
                            「{song.title}」第 {revision.number} 版
                        </Heading>
                        <div className="mt-1 text-sm text-zinc-500">
                            {revision.user?.name ?? '退会したユーザー'}・{formatDateTime(revision.created_at)}
                            {revision.summary && `・${revision.summary}`}
                        </div>
                        <div className="mt-1 flex gap-4 text-sm">
                            <Link href={`/songs/${song.id}/history`} className="hover:underline">
                                履歴一覧
                            </Link>
                            <Link href={`/songs/${song.id}`} className="hover:underline">
                                最新のコード譜
                            </Link>
                        </div>
                    </div>

                    {isLatest ? (
                        <Badge color="green">最新の版</Badge>
                    ) : (
                        canUpdate && (
                            <Button
                                size="sm"
                                icon={Undo2}
                                onClick={() => {
                                    if (confirm(`第 ${revision.number} 版の内容に戻します。よろしいですか？`)) {
                                        router.post(`/songs/${song.id}/revisions/${revision.number}/restore`);
                                    }
                                }}
                            >
                                この版に戻す
                            </Button>
                        )
                    )}
                </header>

                <div className="mb-4 flex gap-1 border-b border-zinc-200 text-sm dark:border-zinc-700" role="tablist">
                    {(Object.keys(tabs) as (keyof typeof tabs)[]).map((key) => (
                        <button
                            key={key}
                            type="button"
                            role="tab"
                            aria-selected={tab === key}
                            onClick={() => setTab(key)}
                            className={cx(
                                '-mb-px border-b-2 px-3 py-2',
                                tab === key ? 'border-zinc-800 font-semibold dark:border-white' : 'border-transparent text-zinc-500',
                            )}
                        >
                            {tabs[key]}
                        </button>
                    ))}
                </div>

                {tab === 'diff' ? (
                    <section>
                        {changes.length > 0 && (
                            <table className="mb-4 w-full text-sm">
                                <tbody className="divide-y divide-zinc-200 dark:divide-zinc-700">
                                    {changes.map((change) => (
                                        <tr key={change.label}>
                                            <th className="w-28 py-1 text-left font-normal text-zinc-500">{change.label}</th>
                                            <td className="py-1">
                                                <del className="text-red-700 dark:text-red-400">{change.old || '（なし）'}</del> →{' '}
                                                <ins className="text-green-700 no-underline dark:text-green-400">{change.new || '（なし）'}</ins>
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        )}

                        <div className="overflow-x-auto rounded-lg border border-zinc-200 font-mono text-sm dark:border-zinc-700">
                            {diff.every((row) => row.type === 'skipped') && <div className="px-3 py-2 font-sans text-zinc-500">本文の変更はありません。</div>}
                            {diff.map((row, i) => (row.type === 'skipped' ? <Skipped key={i} lines={row.lines} /> : <DiffLine key={i} row={row} />))}
                        </div>
                    </section>
                ) : (
                    <ChordSheet blocks={blocks} />
                )}
            </div>
        </AppLayout>
    );
}

function DiffLine({ row, muted = false }: { row: { type: 'same' | 'added' | 'removed'; line: string }; muted?: boolean }) {
    return (
        <div
            className={cx(
                'px-3 py-0.5 whitespace-pre-wrap',
                row.type === 'added' && 'bg-green-50 text-green-900 dark:bg-green-950 dark:text-green-200',
                row.type === 'removed' && 'bg-red-50 text-red-900 line-through decoration-red-400/60 dark:bg-red-950 dark:text-red-200',
                (row.type === 'same' || muted) && 'text-zinc-500',
            )}
        >
            <span className="mr-2 select-none" aria-hidden>
                {marks[row.type]}
            </span>
            {row.line === '' ? ' ' : row.line}
        </div>
    );
}

function Skipped({ lines }: { lines: string[] }) {
    const [open, setOpen] = useState(false);

    if (open) {
        return lines.map((line, i) => <DiffLine key={i} row={{ type: 'same', line }} />);
    }

    return (
        <button
            type="button"
            onClick={() => setOpen(true)}
            className="block w-full bg-zinc-100 px-3 py-1 text-left font-sans text-xs text-zinc-500 hover:bg-zinc-200 dark:bg-zinc-800 dark:hover:bg-zinc-700"
        >
            <ChevronsUpDown size={14} className="inline" aria-hidden /> 変更のない {lines.length} 行を表示
        </button>
    );
}
