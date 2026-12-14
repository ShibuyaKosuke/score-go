// サーバーは UTC の ISO 文字列で返す。表示は日本時間に固定（PHP 版と同じ Asia/Tokyo）...
const dateTime = new Intl.DateTimeFormat('ja-JP', {
    timeZone: 'Asia/Tokyo',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
});

export function formatDateTime(iso: string): string {
    return dateTime.format(new Date(iso));
}

const date = new Intl.DateTimeFormat('ja-JP', { timeZone: 'Asia/Tokyo', year: 'numeric', month: '2-digit', day: '2-digit' });

export function formatDate(iso: string): string {
    return date.format(new Date(iso));
}
