import Pagination from '@/components/Pagination';
import SongList from '@/components/SongList';
import { Heading } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Paginated, Song } from '@/types';

export default function Ranking({ songs }: { songs: Paginated<Song> }) {
    return (
        <AppLayout title="人気ランキング">
            <div className="mx-auto max-w-3xl">
                <Heading level={1} size="xl" className="mb-4">
                    人気ランキング
                </Heading>
                <SongList songs={songs.data} rankOffset={(songs.from ?? 1) - 1} />
                <Pagination links={songs.links} />
            </div>
        </AppLayout>
    );
}
