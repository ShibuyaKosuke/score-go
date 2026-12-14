// 他の人（投稿者など）として見える情報は id と name だけ...
export type User = {
    id: number;
    name: string;
};

// ログイン中の本人...
export type Me = User & {
    email: string;
    email_verified_at: string | null;
    is_admin: boolean;
};

export type Artist = {
    id: number;
    name: string;
    name_kana: string | null;
    songs_count?: number;
};

export type Song = {
    id: number;
    user_id: number;
    artist_id: number;
    title: string;
    title_kana: string | null;
    original_key: string | null;
    capo: number;
    bpm: number | null;
    body: string;
    views: number;
    is_published: boolean;
    created_at: string;
    updated_at: string;
    artist?: Artist;
    user?: User | null;
};

export type PageLink = { url: string | null; label: string; page?: number; active: boolean };

export type Paginated<T> = {
    data: T[];
    current_page: number;
    last_page: number;
    total: number;
    from: number | null;
    to: number | null;
    links: PageLink[];
};

export type SharedProps = {
    name: string;
    auth: { user: Me | null };
    status: string | null;
};

export type Revision = {
    id: number;
    song_id: number;
    number: number;
    summary: string | null;
    user: User | null;
    created_at: string;
};
