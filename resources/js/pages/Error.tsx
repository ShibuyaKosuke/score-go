import { Head, Link } from '@inertiajs/react';

const messages: Record<number, string> = {
    403: 'このページを見る権限がありません。',
    404: 'ページが見つかりません。',
    419: 'ページの有効期限が切れました。もう一度お試しください。',
    429: 'アクセスが多すぎます。しばらくしてからお試しください。',
    500: 'サーバーでエラーが起きました。',
    503: 'ただいまメンテナンス中です。',
};

export default function Error({ error }: { error: { status: number; message: string } }) {
    return (
        <div className="flex min-h-screen flex-col items-center justify-center gap-4 bg-white px-6 text-zinc-700 dark:bg-zinc-800 dark:text-zinc-200">
            <Head title={String(error.status)} />
            <main className="flex items-center gap-4">
                <span className="border-r border-zinc-300 pr-4 text-lg font-medium">{error.status}</span>
                <p className="text-sm">{messages[error.status] ?? error.message}</p>
            </main>
            <Link href="/" className="text-sm underline">
                トップへ戻る
            </Link>
        </div>
    );
}
