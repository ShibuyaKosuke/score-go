import { Link, usePoll } from '@inertiajs/react';
import { RefreshCw, Search } from 'lucide-react';
import { useEffect, useState } from 'react';

import Pagination from '@/components/Pagination';
import { Badge, Heading, Input, Text, cx } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { formatDate } from '@/lib/format';
import { useLiveQuery } from '@/lib/useLiveQuery';
import type { Paginated, Song, User } from '@/types';

type Stat = { label: string; value: string };
type Analysis = {
    id: number;
    original_name: string;
    status: 'pending' | 'processing' | 'done' | 'failed';
    error: string | null;
    user: User;
    song: Song | null;
    finished: boolean;
    duration_label: string | null;
    created_at: string;
};
type AdminUser = User & { email: string; is_admin: boolean; songs_count: number; audio_analyses_count: number; created_at: string };
type AdminSong = Song & { user: User | null; created_at: string };

type Props = {
    tab: 'overview' | 'analyses' | 'users' | 'songs';
    q: string;
    stats?: Stat[];
    analysisStats?: Stat[];
    analyses?: Analysis[];
    running?: boolean;
    users?: Paginated<AdminUser>;
    songs?: Paginated<AdminSong>;
};

const tabs = { overview: '概要', analyses: '音声解析', users: 'ユーザー', songs: '曲' } as const;
const time = new Intl.DateTimeFormat('ja-JP', { timeZone: 'Asia/Tokyo', month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' });
const th = 'px-3 py-2';
const td = 'px-3 py-2';

export default function Index(props: Props) {
    const { tab } = props;

    return (
        <AppLayout title="管理画面">
            <div className="mx-auto max-w-5xl">
                <Heading level={1} size="xl" className="mb-4">
                    管理画面
                </Heading>

                <nav className="mb-6 flex gap-1 border-b border-zinc-200 text-sm dark:border-zinc-700">
                    {(Object.keys(tabs) as (keyof typeof tabs)[]).map((key) => (
                        <Link
                            key={key}
                            href={`/admin?tab=${key}`}
                            className={cx(
                                '-mb-px border-b-2 px-3 py-2',
                                tab === key ? 'border-zinc-800 font-semibold dark:border-white' : 'border-transparent text-zinc-500',
                            )}
                        >
                            {tabs[key]}
                        </Link>
                    ))}
                </nav>

                {tab === 'overview' && <Overview stats={props.stats!} analysisStats={props.analysisStats!} />}
                {tab === 'analyses' && <Analyses analyses={props.analyses!} running={props.running!} />}
                {tab === 'users' && <Users users={props.users!} q={props.q} />}
                {tab === 'songs' && <Songs songs={props.songs!} q={props.q} />}
            </div>
        </AppLayout>
    );
}

function StatGrid({ stats, columns }: { stats: Stat[]; columns: string }) {
    return (
        <dl className={cx('grid grid-cols-2 gap-3', columns)}>
            {stats.map((stat) => (
                <div key={stat.label} className="rounded-lg border border-zinc-200 px-4 py-3 dark:border-zinc-700">
                    <dt className="text-xs text-zinc-500">{stat.label}</dt>
                    <dd className="mt-1 text-lg font-semibold tabular-nums">{stat.value}</dd>
                </div>
            ))}
        </dl>
    );
}

function Overview({ stats, analysisStats }: { stats: Stat[]; analysisStats: Stat[] }) {
    return (
        <div className="space-y-8">
            <section>
                <Heading size="lg" className="mb-3">
                    全体
                </Heading>
                <StatGrid stats={stats} columns="sm:grid-cols-4" />
            </section>
            <section>
                <Heading size="lg" className="mb-3">
                    音声解析（記録が残っている直近 1 日）
                </Heading>
                <StatGrid stats={analysisStats} columns="sm:grid-cols-3" />
            </section>
        </div>
    );
}

function Table({ head, children }: { head: React.ReactNode; children: React.ReactNode }) {
    return (
        <div className="overflow-x-auto rounded-lg border border-zinc-200 dark:border-zinc-700">
            <table className="w-full text-left text-sm">
                <thead className="bg-zinc-50 text-xs text-zinc-500 dark:bg-zinc-900">
                    <tr>{head}</tr>
                </thead>
                <tbody className="divide-y divide-zinc-200 dark:divide-zinc-700">{children}</tbody>
            </table>
        </div>
    );
}

function Analyses({ analyses, running }: { analyses: Analysis[]; running: boolean }) {
    const { start, stop } = usePoll(5000, { only: ['analyses', 'running'] }, { autoStart: false });
    useEffect(() => {
        if (running) start();
        else stop();
    }, [running, start, stop]);

    return (
        <section>
            <Table
                head={
                    <>
                        <th className={th}>受付</th>
                        <th className={th}>ユーザー</th>
                        <th className={th}>ファイル</th>
                        <th className={th}>状態</th>
                        <th className={cx(th, 'text-right')}>解析時間</th>
                    </>
                }
            >
                {analyses.length === 0 && (
                    <tr>
                        <td colSpan={5} className="px-3 py-8 text-center text-zinc-500">
                            直近 1 日の解析はありません。
                        </td>
                    </tr>
                )}
                {analyses.map((a) => (
                    <tr key={a.id}>
                        <td className={cx(td, 'whitespace-nowrap text-zinc-500 tabular-nums')}>{time.format(new Date(a.created_at))}</td>
                        <td className={td}>{a.user?.name}</td>
                        <td className={cx(td, 'max-w-64 truncate')}>{a.original_name}</td>
                        <td className={td}>
                            {!a.finished ? (
                                <span className="flex items-center gap-1 text-zinc-500">
                                    <RefreshCw size={16} className="animate-spin" aria-hidden />
                                    {a.status === 'pending' ? '順番待ち' : '解析中'}
                                </span>
                            ) : a.status === 'failed' ? (
                                <span className="text-red-600 dark:text-red-400">失敗: {a.error}</span>
                            ) : (
                                <>
                                    <span className="text-green-700 dark:text-green-400">成功</span>
                                    {a.song && <span className="text-zinc-500"> → {a.song.title}</span>}
                                </>
                            )}
                        </td>
                        <td className={cx(td, 'text-right whitespace-nowrap tabular-nums')}>{a.duration_label ?? '—'}</td>
                    </tr>
                ))}
            </Table>
            <Text className="mt-2 text-xs">解析の記録は 1 日で消えます。解析時間に順番待ちの時間は含みません。</Text>
        </section>
    );
}

function SearchBox({ q, tab, placeholder }: { q: string; tab: string; placeholder: string }) {
    const [value, setValue] = useState(q);
    useLiveQuery({ tab, q: value }, ['users', 'songs', 'q']);

    return (
        <div className="relative mb-3">
            <Search size={16} className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-zinc-400" aria-hidden />
            <Input value={value} onChange={(e) => setValue(e.target.value)} placeholder={placeholder} aria-label={placeholder} className="pl-9" />
        </div>
    );
}

function Users({ users, q }: { users: Paginated<AdminUser>; q: string }) {
    return (
        <>
            <SearchBox q={q} tab="users" placeholder="名前・メールアドレス" />
            <Table
                head={
                    <>
                        <th className={th}>ID</th>
                        <th className={th}>名前</th>
                        <th className={th}>メールアドレス</th>
                        <th className={cx(th, 'text-right')}>曲</th>
                        <th className={cx(th, 'text-right')}>解析（1 日）</th>
                        <th className={th}>登録日</th>
                    </>
                }
            >
                {users.data.length === 0 && (
                    <tr>
                        <td colSpan={6} className="px-3 py-8 text-center text-zinc-500">
                            見つかりません。
                        </td>
                    </tr>
                )}
                {users.data.map((user) => (
                    <tr key={user.id}>
                        <td className={cx(td, 'text-zinc-500 tabular-nums')}>{user.id}</td>
                        <td className={td}>
                            {user.name} {user.is_admin && <Badge color="blue">管理者</Badge>}
                        </td>
                        <td className={td}>{user.email}</td>
                        <td className={cx(td, 'text-right tabular-nums')}>{user.songs_count.toLocaleString()}</td>
                        <td className={cx(td, 'text-right tabular-nums')}>{user.audio_analyses_count.toLocaleString()}</td>
                        <td className={cx(td, 'whitespace-nowrap text-zinc-500 tabular-nums')}>{formatDate(user.created_at)}</td>
                    </tr>
                ))}
            </Table>
            <Pagination links={users.links} />
        </>
    );
}

function Songs({ songs, q }: { songs: Paginated<AdminSong>; q: string }) {
    return (
        <>
            <SearchBox q={q} tab="songs" placeholder="曲名・アーティスト名" />
            <Table
                head={
                    <>
                        <th className={th}>曲名</th>
                        <th className={th}>アーティスト</th>
                        <th className={th}>投稿者</th>
                        <th className={th}>状態</th>
                        <th className={cx(th, 'text-right')}>表示</th>
                        <th className={th}>投稿日</th>
                    </>
                }
            >
                {songs.data.length === 0 && (
                    <tr>
                        <td colSpan={6} className="px-3 py-8 text-center text-zinc-500">
                            見つかりません。
                        </td>
                    </tr>
                )}
                {songs.data.map((song) => (
                    <tr key={song.id}>
                        <td className={cx(td, 'max-w-64 truncate')}>
                            {song.is_published ? (
                                <Link href={`/songs/${song.id}`} className="hover:underline">
                                    {song.title}
                                </Link>
                            ) : (
                                song.title
                            )}
                        </td>
                        <td className={cx(td, 'max-w-48 truncate')}>{song.artist?.name}</td>
                        <td className={td}>{song.user?.name ?? '退会したユーザー'}</td>
                        <td className={td}>{song.is_published ? <Badge color="green">公開</Badge> : <Badge color="amber">下書き</Badge>}</td>
                        <td className={cx(td, 'text-right tabular-nums')}>{song.views.toLocaleString()}</td>
                        <td className={cx(td, 'whitespace-nowrap text-zinc-500 tabular-nums')}>{formatDate(song.created_at)}</td>
                    </tr>
                ))}
            </Table>
            <Pagination links={songs.links} />
        </>
    );
}

