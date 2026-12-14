import { Link, useForm } from '@inertiajs/react';
import { Plus } from 'lucide-react';

import { Button, Field, Heading, Input } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';

export type Setlist = { id: number; name: string; performed_on: string | null; songs_count?: number };

export function formatPerformedOn(date: string) {
    const [y, m, d] = date.slice(0, 10).split('-').map(Number);
    return `${y}/${m}/${d}`;
}

export default function Index({ setlists }: { setlists: Setlist[] }) {
    const form = useForm({ name: '', performed_on: '' });

    return (
        <AppLayout title="セットリスト">
            <div className="mx-auto max-w-3xl space-y-6">
                <Heading level={1} size="xl">
                    セットリスト
                </Heading>

                <form
                    className="flex flex-wrap items-end gap-2"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.transform((d) => ({ ...d, performed_on: d.performed_on || null }));
                        form.post('/setlists');
                    }}
                >
                    <Field label="新しいセットリスト" htmlFor="name" error={form.errors.name} className="min-w-48 flex-1">
                        <Input id="name" value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} placeholder="例: 10/20 ライブ" />
                    </Field>
                    <Field label="演奏日（任意）" htmlFor="performed_on" error={form.errors.performed_on} className="w-44">
                        <Input id="performed_on" type="date" value={form.data.performed_on} onChange={(e) => form.setData('performed_on', e.target.value)} />
                    </Field>
                    <Button type="submit" variant="primary" icon={Plus} disabled={form.processing}>
                        作る
                    </Button>
                </form>

                <ul className="divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-700 dark:border-zinc-700">
                    {setlists.length === 0 && (
                        <li className="px-4 py-8 text-center text-sm text-zinc-500">セットリストはまだありません。曲のページの「セットリスト」ボタンからも作れます。</li>
                    )}
                    {setlists.map((setlist) => (
                        <li key={setlist.id}>
                            <Link href={`/setlists/${setlist.id}`} className="flex items-center gap-3 px-4 py-3 hover:bg-zinc-50 dark:hover:bg-zinc-700">
                                <span className="min-w-0 flex-1 truncate font-medium">{setlist.name}</span>
                                {setlist.performed_on && <span className="shrink-0 text-sm text-zinc-500 tabular-nums">{formatPerformedOn(setlist.performed_on)}</span>}
                                <span className="w-12 shrink-0 text-right text-xs text-zinc-500 tabular-nums">{setlist.songs_count} 曲</span>
                            </Link>
                        </li>
                    ))}
                </ul>
            </div>
        </AppLayout>
    );
}
