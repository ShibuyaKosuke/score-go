import { Link, router, usePage } from '@inertiajs/react';
import { ChevronDown, ChevronLeft, ChevronRight, Clock, EyeOff, Heart, ListMusic, PencilLine, Play, Plus, Square, Undo2 } from 'lucide-react';
import { useEffect, useMemo, useRef, useState } from 'react';

import ChordSheet from '@/components/ChordSheet';
import Dropdown from '@/components/Dropdown';
import SongList from '@/components/SongList';
import { Button, Callout, Heading, Input, cx } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { diagramSvg, suggestCapo, transposeChord, transposeKey, voicing } from '@/lib/chords';
import { debounced, sendJSON } from '@/lib/http';
import type { SharedProps, Song, User } from '@/types';
import type { Block } from '@/types/chordpro';

type ViewerSettings = { fontSize?: number; speed?: number; showDiagrams?: boolean };
type SetlistChoice = { id: number; name: string; songs_count: number; selected: boolean };
type SetlistNav = { setlist: { id: number; name: string }; number: number; total: number; prev: Song | null; next: Song | null };

type Props = {
    song: Song & { artist: NonNullable<Song['artist']>; user: User | null };
    blocks: Block[];
    chords: string[];
    latestRevision: { number: number; user: User | null } | null;
    related: Song[];
    favoriteCount: number;
    favorited: boolean;
    canUpdate: boolean;
    viewerSettings: ViewerSettings | null;
    songSettings: { transpose: number; capo: number } | null;
    setlistNav: SetlistNav | null;
    setlists: SetlistChoice[];
};

const store = {
    get<T>(name: string, fallback: T): T {
        try {
            const v = localStorage.getItem('score.' + name);
            return v === null ? fallback : (JSON.parse(v) as T);
        } catch {
            return fallback;
        }
    },
    set(name: string, value: unknown) {
        try {
            localStorage.setItem('score.' + name, JSON.stringify(value));
        } catch {
            // プライベートブラウズ等で保存できなくても表示には影響しない
        }
    },
};

export default function Show(props: Props) {
    const { song, blocks, chords, viewerSettings, songSettings } = props;
    const user = usePage<SharedProps>().props.auth.user;

    // 本文のコードは「登録時のカポ(song.capo)で押さえる形」。実音 = 本文 + song.capo、表示 = 実音 + transpose - capo...
    const [transpose, setTranspose] = useState(songSettings?.transpose ?? 0);
    const [capo, setCapo] = useState(songSettings?.capo ?? song.capo);
    const saved = <T,>(name: keyof ViewerSettings, fallback: T) => (viewerSettings?.[name] as T | undefined) ?? store.get(name, fallback);
    const [fontSize, setFontSize] = useState(() => saved('fontSize', 16));
    const [speed, setSpeed] = useState(() => saved('speed', 3));
    const [showDiagrams, setShowDiagrams] = useState(() => saved('showDiagrams', true));

    const saveViewer = useMemo(() => debounced<ViewerSettings>((body) => user && sendJSON('/viewer-settings', 'PUT', body)), [user]);
    const saveSong = useMemo(
        () => debounced<{ transpose: number; capo: number }>((body) => user && sendJSON(`/songs/${song.id}/viewer-settings`, 'PUT', body)),
        [user, song.id],
    );

    const first = useRef(true);
    useEffect(() => {
        if (first.current) return;
        saveSong({ transpose, capo });
    }, [transpose, capo, saveSong]);
    useEffect(() => {
        if (first.current) return;
        store.set('fontSize', fontSize);
        store.set('speed', speed);
        store.set('showDiagrams', showDiagrams);
        saveViewer({ fontSize, speed, showDiagrams });
    }, [fontSize, speed, showDiagrams, saveViewer]);
    useEffect(() => {
        first.current = false;
    }, []);

    const bodyKey = song.original_key ? transposeKey(song.original_key, -song.capo) : null;
    const shift = song.capo + transpose - capo;
    const playingKey = bodyKey ? transposeKey(bodyKey, shift) : null;
    const display = (chord: string) => transposeChord(chord, shift, bodyKey);

    const diagrams = useMemo(() => {
        const seen = new Set<string>();
        return chords
            .map((c) => transposeChord(c, shift, bodyKey))
            .filter((name) => !seen.has(name) && (seen.add(name), true))
            .map((name) => ({ name, v: voicing(name) }))
            .filter((d) => d.v)
            .map((d) => ({ name: d.name, approx: d.v!.approx, svg: diagramSvg(d.v!.frets) }));
    }, [chords, shift, bodyKey]);

    const keyOptions = Array.from({ length: 12 }, (_, i) => i - 6).map((value) => ({
        value,
        key: song.original_key ? transposeKey(song.original_key, value) : '',
        amount: value === 0 ? '原曲' : (value > 0 ? '+' : '') + value,
    }));
    const currentKey = keyOptions.find((o) => o.value === transpose) ?? keyOptions[6];

    const scrolling = useAutoScroll(speed);

    return (
        <AppLayout title={`${song.title} / ${song.artist.name} コード譜`}>
            <div className="mx-auto max-w-4xl">
                {props.setlistNav && <SetlistNavBar nav={props.setlistNav} />}

                {!song.is_published && (
                    <Callout variant="warning" icon={EyeOff} heading="下書き（非公開）です。あなたにだけ表示されています。" className="mb-4" />
                )}

                <header className="mb-4 flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <Heading level={1} size="xl">
                            {song.title}
                        </Heading>
                        <Link href={`/artists/${song.artist_id}`} className="text-lg text-zinc-600 hover:underline dark:text-zinc-300">
                            {song.artist.name}
                        </Link>
                        <div className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-sm text-zinc-500">
                            {song.original_key && <span>原曲キー: {song.original_key}</span>}
                            <span>{song.capo ? `カポ ${song.capo}` : 'カポなし'}</span>
                            {song.bpm && <span>BPM {song.bpm}</span>}
                            <span>{song.views.toLocaleString()} 回表示</span>
                            <span>投稿: {song.user?.name ?? '退会したユーザー'}</span>
                            {props.latestRevision && props.latestRevision.number > 1 && (
                                <Link href={`/songs/${song.id}/history`} className="hover:underline">
                                    最終更新: {props.latestRevision.user?.name ?? '退会したユーザー'}（第 {props.latestRevision.number} 版）
                                </Link>
                            )}
                        </div>
                    </div>

                    <div className="relative flex flex-wrap items-center gap-2">
                        <FavoriteButton songId={song.id} favorited={props.favorited} count={props.favoriteCount} loggedIn={!!user} />
                        <SetlistButton songId={song.id} setlists={props.setlists} loggedIn={!!user} />
                        <Button size="sm" variant="ghost" icon={Clock} href={`/songs/${song.id}/history`}>
                            履歴
                        </Button>
                        {user ? (
                            props.canUpdate && (
                                <Button size="sm" icon={PencilLine} href={`/songs/${song.id}/edit`}>
                                    編集
                                </Button>
                            )
                        ) : (
                            <Button size="sm" icon={PencilLine} href="/login">
                                ログインして編集
                            </Button>
                        )}
                    </div>
                </header>

                <div className="sticky top-0 z-10 -mx-2 mb-4 flex flex-wrap items-center gap-x-5 gap-y-2 rounded-lg border border-zinc-200 bg-white/95 px-3 py-2 text-sm backdrop-blur dark:border-zinc-700 dark:bg-zinc-800/95">
                    {/* ネイティブの select は macOS で文字幅をそろえられないので、キーと移調量を左右に振り分ける自前のリスト */}
                    <div className="flex items-center gap-1">
                        <span id="transpose-label" className="text-zinc-500">
                            キー
                        </span>
                        <Dropdown
                            align="start"
                            className="w-28 min-w-0 py-1"
                            trigger={({ open, toggle }) => (
                                <button
                                    type="button"
                                    id="transpose"
                                    aria-haspopup="listbox"
                                    aria-labelledby="transpose-label"
                                    aria-expanded={open}
                                    onClick={toggle}
                                    onKeyDown={(e) => {
                                        if (e.key === 'ArrowDown') {
                                            e.preventDefault();
                                            setTranspose((t) => Math.min(5, t + 1));
                                        } else if (e.key === 'ArrowUp') {
                                            e.preventDefault();
                                            setTranspose((t) => Math.max(-6, t - 1));
                                        }
                                    }}
                                    className="flex w-28 items-center gap-1 rounded border border-zinc-300 px-2 py-0.5 font-semibold tabular-nums dark:border-zinc-600"
                                >
                                    <span className="flex-1 text-left">{currentKey.key}</span>
                                    <span className="text-right">{currentKey.amount}</span>
                                    <ChevronDown size={14} className="text-zinc-400" aria-hidden />
                                </button>
                            )}
                        >
                            {(close) => (
                                <ul role="listbox" aria-labelledby="transpose-label">
                                    {keyOptions.map((option) => (
                                        <li
                                            key={option.value}
                                            role="option"
                                            aria-selected={option.value === transpose}
                                            onClick={() => {
                                                setTranspose(option.value);
                                                close();
                                            }}
                                            className={cx(
                                                'flex cursor-pointer gap-1 rounded px-2 py-0.5 pr-7 tabular-nums hover:bg-zinc-100 dark:hover:bg-zinc-700',
                                                option.value === transpose && 'bg-zinc-100 font-semibold dark:bg-zinc-700',
                                            )}
                                        >
                                            <span className="flex-1">{option.key}</span>
                                            <span className="text-right">{option.amount}</span>
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </Dropdown>
                    </div>

                    <div className="flex items-center gap-1">
                        <label htmlFor="capo" className="text-zinc-500">
                            カポ
                        </label>
                        <select
                            id="capo"
                            value={capo}
                            onChange={(e) => setCapo(Number(e.target.value))}
                            className="rounded border border-zinc-300 bg-transparent px-1 py-0.5 dark:border-zinc-600"
                        >
                            {Array.from({ length: 12 }, (_, i) => (
                                <option key={i} value={i}>
                                    {i === 0 ? 'なし' : i}
                                </option>
                            ))}
                        </select>
                        <Button size="xs" variant="subtle" onClick={() => setCapo(suggestCapo(chords, song.capo + transpose, bodyKey))}>
                            簡単
                        </Button>
                        {capo > 0 && playingKey && <span className="text-xs text-zinc-500">({playingKey} の形で弾く)</span>}
                    </div>

                    <Button
                        size="xs"
                        variant="ghost"
                        icon={Undo2}
                        onClick={() => {
                            setTranspose(0);
                            setCapo(song.capo);
                        }}
                    >
                        戻す
                    </Button>

                    <div className="flex items-center gap-1">
                        <span className="text-zinc-500">文字</span>
                        <Button size="xs" onClick={() => setFontSize((v) => Math.max(12, v - 2))} aria-label="文字を小さく">
                            小
                        </Button>
                        <Button size="xs" onClick={() => setFontSize((v) => Math.min(32, v + 2))} aria-label="文字を大きく">
                            大
                        </Button>
                    </div>

                    <div className="flex items-center gap-2">
                        <Button size="xs" icon={scrolling.active ? Square : Play} onClick={scrolling.toggle}>
                            {scrolling.active ? '停止' : '自動スクロール'}
                        </Button>
                        <input
                            type="range"
                            min={1}
                            max={10}
                            value={speed}
                            onChange={(e) => setSpeed(Number(e.target.value))}
                            className="w-20"
                            aria-label="スクロール速度"
                        />
                    </div>

                    <label className="flex items-center gap-1">
                        <input type="checkbox" checked={showDiagrams} onChange={(e) => setShowDiagrams(e.target.checked)} /> <span>コード表</span>
                    </label>
                </div>

                {showDiagrams && (
                    <div className="mb-6 flex flex-wrap gap-3">
                        {diagrams.map((d) => (
                            <figure key={d.name} className="flex flex-col items-center text-zinc-800 dark:text-zinc-100">
                                <figcaption className="text-sm font-semibold">{d.name}</figcaption>
                                <div dangerouslySetInnerHTML={{ __html: d.svg }} />
                                {d.approx && <span className="text-[10px] text-zinc-500">≒{d.approx}</span>}
                            </figure>
                        ))}
                    </div>
                )}

                <ChordSheet blocks={blocks} display={display} style={{ fontSize: `${fontSize}px` }} />

                {props.related.length > 0 && (
                    <section className="mt-12">
                        <Heading size="lg" className="mb-3">
                            {song.artist.name} の他の曲
                        </Heading>
                        <SongList songs={props.related} showArtist={false} />
                    </section>
                )}
            </div>
        </AppLayout>
    );
}

function useAutoScroll(speed: number) {
    const [active, setActive] = useState(false);
    const speedRef = useRef(speed);
    speedRef.current = speed;

    useEffect(() => {
        if (!active) return;

        let raf = 0;
        let last: number | null = null;
        let carry = 0;
        const step = (t: number) => {
            if (last !== null) {
                carry += ((t - last) / 1000) * speedRef.current * 8;
                const px = Math.floor(carry);
                if (px > 0) {
                    window.scrollBy(0, px);
                    carry -= px;
                }
                if (window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 1) {
                    setActive(false);
                    return;
                }
            }
            last = t;
            raf = requestAnimationFrame(step);
        };
        raf = requestAnimationFrame(step);
        const stop = router.on('before', () => setActive(false));

        return () => {
            cancelAnimationFrame(raf);
            stop();
        };
    }, [active]);

    return { active, toggle: () => setActive((a) => !a) };
}

function SetlistNavBar({ nav }: { nav: SetlistNav }) {
    const href = (s: Song) => `/songs/${s.id}?setlist=${nav.setlist.id}`;

    return (
        <nav aria-label="セットリスト" className="mb-4 flex items-center gap-2 rounded-lg border border-zinc-200 px-3 py-2 text-sm dark:border-zinc-700">
            {nav.prev ? (
                <Button size="sm" variant="ghost" icon={ChevronLeft} href={href(nav.prev)} aria-label={`前の曲: ${nav.prev.title}`} />
            ) : (
                <span className="w-8" />
            )}
            <Link href={`/setlists/${nav.setlist.id}`} className="min-w-0 flex-1 truncate text-center hover:underline">
                {nav.setlist.name}{' '}
                <span className="text-zinc-500 tabular-nums">
                    {nav.number} / {nav.total}
                </span>
            </Link>
            {nav.next ? (
                <Button size="sm" variant="ghost" iconTrailing={ChevronRight} href={href(nav.next)}>
                    <span className="max-w-40 truncate max-sm:hidden">次: {nav.next.title}</span>
                    <span className="sm:hidden">次</span>
                </Button>
            ) : (
                <span className="text-xs text-zinc-500">最後の曲</span>
            )}
        </nav>
    );
}

function FavoriteButton({ songId, favorited, count, loggedIn }: { songId: number; favorited: boolean; count: number; loggedIn: boolean }) {
    return (
        <Button
            size="sm"
            icon={Heart}
            variant={favorited ? 'primary' : 'filled'}
            onClick={() => {
                if (!loggedIn) {
                    router.visit('/login');
                    return;
                }
                const url = `/songs/${songId}/favorite`;
                const options = { preserveScroll: true, only: ['favorited', 'favoriteCount'] };
                if (favorited) {
                    router.delete(url, options);
                } else {
                    router.post(url, {}, options);
                }
            }}
        >
            {favorited ? 'お気に入り済み' : 'お気に入り'} <span className="tabular-nums">{count}</span>
        </Button>
    );
}

// 曲ページの「セットリスト」ボタン。自分のセットリストへの出し入れと、その場での新規作成...
function SetlistButton({ songId, setlists, loggedIn }: { songId: number; setlists: SetlistChoice[]; loggedIn: boolean }) {
    const page = usePage();
    const notice = (page.flash as Record<string, unknown> | undefined)?.setlistNotice;
    const error = (page.props.errors as Record<string, string>).name;
    const [name, setName] = useState('');
    const selected = setlists.some((s) => s.selected);
    const options = { preserveScroll: true, only: ['setlists', 'errors'] };

    if (!loggedIn) {
        return (
            <Button size="sm" icon={ListMusic} href="/login">
                セットリスト
            </Button>
        );
    }

    return (
        <Dropdown
            className="w-72 space-y-3 p-3 max-sm:fixed max-sm:inset-x-4 max-sm:top-auto max-sm:w-auto"
            trigger={({ open, toggle }) => (
                <Button size="sm" icon={ListMusic} variant={selected ? 'primary' : 'filled'} onClick={toggle} aria-expanded={open}>
                    セットリスト
                </Button>
            )}
        >
            {setlists.length > 0 && (
                <ul className="max-h-64 space-y-1 overflow-y-auto">
                    {setlists.map((setlist) => (
                        <li key={setlist.id}>
                            <label className="flex cursor-pointer items-center gap-2 rounded px-2 py-1 text-sm hover:bg-zinc-100 dark:hover:bg-zinc-700">
                                <input
                                    type="checkbox"
                                    checked={setlist.selected}
                                    onChange={() =>
                                        setlist.selected
                                            ? router.delete(`/setlists/${setlist.id}/songs/${songId}`, options)
                                            : router.post(`/setlists/${setlist.id}/songs`, { song_id: songId }, options)
                                    }
                                />
                                <span className="min-w-0 flex-1 truncate">{setlist.name}</span>
                                <span className="shrink-0 text-xs text-zinc-500 tabular-nums">{setlist.songs_count} 曲</span>
                            </label>
                        </li>
                    ))}
                </ul>
            )}
            <form
                className="flex items-start gap-2"
                onSubmit={(e) => {
                    e.preventDefault();
                    router.post('/setlists', { name, song_id: songId }, { ...options, onSuccess: () => setName('') });
                }}
            >
                <Input
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    placeholder="新しいセットリスト"
                    aria-label="新しいセットリスト名"
                    className="flex-1 py-1"
                />
                <Button type="submit" size="sm" icon={Plus} aria-label="作って追加" />
            </form>
            {error && <p className="text-xs text-red-600 dark:text-red-400">{error}</p>}
            {typeof notice === 'string' && <p className="text-xs text-zinc-500">{notice}</p>}
            <Link href="/setlists" className="block text-xs text-zinc-500 hover:underline">
                セットリストの一覧へ
            </Link>
        </Dropdown>
    );
}
