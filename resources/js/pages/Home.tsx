import { router } from '@inertiajs/react';
import { Search } from 'lucide-react';

import SongList from '@/components/SongList';
import { Button, Heading, Input, Text, TextLink } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Song } from '@/types';

type Props = { latest: Song[]; popular: Song[]; songCount: number; artistCount: number };

export default function Home({ latest, popular, songCount, artistCount }: Props) {
    return (
        <AppLayout>
            <div className="space-y-10">
                <section className="rounded-2xl bg-zinc-100 px-6 py-10 text-center dark:bg-zinc-900">
                    <Heading level={1} size="xl">
                        ギター・ピアノのコード譜を探そう
                    </Heading>
                    <Text className="mt-2">
                        移調・カポ・自動スクロール・コード表つき。{songCount.toLocaleString()} 曲 / {artistCount.toLocaleString()} アーティスト
                    </Text>

                    <form
                        className="mx-auto mt-6 flex max-w-xl gap-2"
                        onSubmit={(event) => {
                            event.preventDefault();
                            const q = String(new FormData(event.currentTarget).get('q') ?? '');
                            router.get('/songs', q ? { q } : {});
                        }}
                    >
                        <div className="relative flex-1">
                            <Search size={16} className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-zinc-400" aria-hidden />
                            <Input name="q" type="search" placeholder="曲名・アーティスト名で検索" className="pl-9" aria-label="曲名・アーティスト名で検索" />
                        </div>
                        <Button type="submit" variant="primary">
                            検索
                        </Button>
                    </form>
                </section>

                <div className="grid gap-8 md:grid-cols-2">
                    <section>
                        <div className="mb-3 flex items-baseline justify-between">
                            <Heading size="lg">人気の曲</Heading>
                            <TextLink href="/ranking" className="text-sm">
                                もっと見る
                            </TextLink>
                        </div>
                        <SongList songs={popular} rankOffset={0} />
                    </section>
                    <section>
                        <div className="mb-3 flex items-baseline justify-between">
                            <Heading size="lg">新着</Heading>
                            <TextLink href="/songs?sort=new" className="text-sm">
                                もっと見る
                            </TextLink>
                        </div>
                        <SongList songs={latest} />
                    </section>
                </div>
            </div>
        </AppLayout>
    );
}
