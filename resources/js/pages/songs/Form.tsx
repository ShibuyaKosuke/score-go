import { router, useForm } from '@inertiajs/react';
import { AlertTriangle } from 'lucide-react';
import { useEffect, useState, type FormEvent } from 'react';

import ChordSheet from '@/components/ChordSheet';
import { Button, Callout, Field, Heading, Input, Select, Text, Textarea } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { sendJSON } from '@/lib/http';
import type { Song } from '@/types';
import type { Block } from '@/types/chordpro';

type Props = {
    song: (Song & { artist: NonNullable<Song['artist']> }) | null;
    baseRevision?: number | null;
    keys: string[];
    canPublish: boolean;
    canDelete: boolean;
};

const placeholder = `{c:イントロ}
|: [C] | [G] | [Am] | [F] :| x2

{c:Aメロ}
[C]歌詞の[G]途中に[Am]コードを[F]書きます

{c:サビ}
{soc}
[F]サビの[G]歌詞[C]
{eoc}`;

async function preview(body: string, convert = false): Promise<{ body: string; blocks: Block[] } | null> {
    const res = await sendJSON('/chord-previews', 'POST', { body, convert });
    return res && res.ok ? res.json() : null;
}

export default function Form({ song, baseRevision = null, keys, canPublish, canDelete }: Props) {
    const form = useForm({
        title: song?.title ?? '',
        title_kana: song?.title_kana ?? '',
        artist_name: song?.artist.name ?? '',
        artist_kana: song?.artist.name_kana ?? '',
        original_key: song?.original_key ?? '',
        capo: song?.capo ?? 0,
        bpm: song?.bpm ? String(song.bpm) : '',
        body: song?.body ?? '',
        is_published: song ? song.is_published : true,
        summary: '',
        base_revision: baseRevision,
    });
    const { data, setData, errors, processing } = form;
    const [blocks, setBlocks] = useState<Block[]>([]);
    const [suggestions, setSuggestions] = useState<string[]>([]);

    useEffect(() => {
        const timer = setTimeout(async () => setBlocks((await preview(data.body))?.blocks ?? []), 400);
        return () => clearTimeout(timer);
    }, [data.body]);

    useEffect(() => {
        if (!data.artist_name) return setSuggestions([]);
        const timer = setTimeout(async () => {
            const res = await fetch(`/artist-suggestions?q=${encodeURIComponent(data.artist_name)}`, { headers: { Accept: 'application/json' } });
            if (res.ok) setSuggestions(await res.json());
        }, 300);
        return () => clearTimeout(timer);
    }, [data.artist_name]);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.transform((d) => ({ ...d, bpm: d.bpm === '' ? null : Number(d.bpm), capo: Number(d.capo) }));
        if (song) {
            form.put(`/songs/${song.id}`);
        } else {
            form.post('/songs');
        }
    };

    const title = song ? `「${song.title}」を編集` : 'コード譜を投稿';

    return (
        <AppLayout title={title}>
            <Heading level={1} size="xl" className="mb-6">
                {title}
            </Heading>

            <div className="grid gap-8 lg:grid-cols-2">
                <form onSubmit={submit} className="space-y-5">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field label="曲名" htmlFor="title" error={errors.title}>
                            <Input id="title" value={data.title} onChange={(e) => setData('title', e.target.value)} required />
                        </Field>
                        <Field label="曲名の読み（ひらがな）" htmlFor="title_kana" error={errors.title_kana}>
                            <Input id="title_kana" value={data.title_kana} onChange={(e) => setData('title_kana', e.target.value)} placeholder="任意・検索用" />
                        </Field>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field label="アーティスト名" htmlFor="artist_name" error={errors.artist_name}>
                            <Input
                                id="artist_name"
                                value={data.artist_name}
                                onChange={(e) => setData('artist_name', e.target.value)}
                                list="artist-suggestions"
                                autoComplete="off"
                                required
                            />
                            <datalist id="artist-suggestions">
                                {suggestions.map((name) => (
                                    <option key={name} value={name} />
                                ))}
                            </datalist>
                        </Field>
                        <Field label="アーティスト名の読み" htmlFor="artist_kana" error={errors.artist_kana}>
                            <Input
                                id="artist_kana"
                                value={data.artist_kana}
                                onChange={(e) => setData('artist_kana', e.target.value)}
                                placeholder="新しいアーティストのときだけ使います"
                            />
                        </Field>
                    </div>

                    <div className="grid grid-cols-3 gap-4">
                        <Field label="原曲キー" htmlFor="original_key" error={errors.original_key}>
                            <Select id="original_key" value={data.original_key} onChange={(e) => setData('original_key', e.target.value)}>
                                <option value="">不明</option>
                                {keys.map((key) => (
                                    <option key={key} value={key}>
                                        {key}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                        <Field label="カポ" htmlFor="capo" error={errors.capo}>
                            <Select id="capo" value={data.capo} onChange={(e) => setData('capo', Number(e.target.value))}>
                                {Array.from({ length: 12 }, (_, i) => (
                                    <option key={i} value={i}>
                                        {i === 0 ? 'なし' : i}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                        <Field label="BPM" htmlFor="bpm" error={errors.bpm}>
                            <Input id="bpm" type="number" min={20} max={300} value={data.bpm} onChange={(e) => setData('bpm', e.target.value)} />
                        </Field>
                    </div>

                    <Field
                        label={
                            <span className="flex items-end justify-between">
                                本文
                                <Button
                                    size="xs"
                                    variant="subtle"
                                    onClick={async () => {
                                        const converted = await preview(data.body, true);
                                        if (converted) setData('body', converted.body);
                                    }}
                                >
                                    コード上段形式を変換
                                </Button>
                            </span>
                        }
                        htmlFor="body"
                        error={errors.body}
                        description={
                            <>
                                <code>[C]</code> のように角括弧でコードを書くと直後の歌詞の上に表示されます。<code>{'{c:サビ}'}</code> で見出し、
                                <code>{'{soc}'}</code>〜<code>{'{eoc}'}</code> でサビ範囲。<code>|</code> <code>||</code> <code>|:</code> <code>:|</code> で小節線。
                                <code>|: [C] [G] | [Am] | [%] :| x2</code> のようにコードと小節線だけの行は小節をそろえて表示します（<code>%</code>{' '}
                                は前の小節と同じ）。ChordWiki の書き方（<code>|[Am]---- ----|</code> の拍の記号、<code>&gt;</code> のアクセント、
                                <code>【サビ】</code> の見出し）もそのまま使えます。カポありの曲はカポをつけた状態の押さえ方で書いてください。
                            </>
                        }
                    >
                        <Textarea
                            id="body"
                            rows={22}
                            value={data.body}
                            onChange={(e) => setData('body', e.target.value)}
                            className="font-mono text-sm"
                            placeholder={placeholder}
                        />
                    </Field>

                    {canPublish && (
                        <label className="flex items-center gap-2 text-sm">
                            <input type="checkbox" checked={data.is_published} onChange={(e) => setData('is_published', e.target.checked)} />
                            公開する（外すと下書きとして自分だけに表示）
                        </label>
                    )}

                    {song && (
                        <Field label="編集内容のメモ" htmlFor="summary" error={errors.summary} description="変更は履歴に残り、いつでも前の版に戻せます。">
                            <Input id="summary" value={data.summary} onChange={(e) => setData('summary', e.target.value)} placeholder="例: サビのコードを修正" maxLength={200} />
                        </Field>
                    )}

                    {(errors as Record<string, string>).conflict && song && (
                        <Callout variant="danger" icon={AlertTriangle} heading={(errors as Record<string, string>).conflict}>
                            <a href={`/songs/${song.id}/history`} target="_blank" rel="noreferrer" className="underline">
                                履歴を開く
                            </a>
                        </Callout>
                    )}

                    <div className="flex items-center gap-3">
                        <Button type="submit" variant="primary" disabled={processing}>
                            {song ? '更新する' : '投稿する'}
                        </Button>
                        {song && (
                            <>
                                <Button href={`/songs/${song.id}`} variant="ghost">
                                    キャンセル
                                </Button>
                                <div className="flex-1" />
                                {canDelete && (
                                    <Button
                                        variant="danger"
                                        onClick={() => {
                                            if (confirm('この曲を削除します。よろしいですか？')) router.delete(`/songs/${song.id}`);
                                        }}
                                    >
                                        削除
                                    </Button>
                                )}
                            </>
                        )}
                    </div>
                </form>

                <section>
                    <Heading className="mb-2">プレビュー</Heading>
                    <div className="max-h-[80vh] overflow-auto rounded-lg border border-zinc-200 p-4 dark:border-zinc-700">
                        {blocks.length === 0 ? <Text>本文を入力するとここに表示されます。</Text> : <ChordSheet blocks={blocks} />}
                    </div>
                </section>
            </div>
        </AppLayout>
    );
}
