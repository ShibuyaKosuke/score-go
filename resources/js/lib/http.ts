// Inertia を通さない裏での保存（表示設定など）。fetch は XSRF-TOKEN クッキーを自分で読まないので付けて送る...
function xsrfToken(): string {
    const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : '';
}

export function sendJSON(url: string, method: 'PUT' | 'POST', body: unknown) {
    return fetch(url, {
        method,
        headers: {
            'Content-Type': 'application/json',
            Accept: 'application/json',
            'X-XSRF-TOKEN': xsrfToken(),
        },
        body: JSON.stringify(body),
        keepalive: true,
    }).catch(() => {
        // 保存に失敗しても表示には影響しない（ブラウザ側には残っている）...
    });
}

// debounced は最後の変更から少し待ってまとめて送る。つまみを動かすたびに送らないため...
export function debounced<T extends Record<string, unknown>>(send: (body: T) => void, wait = 800) {
    let pending: Partial<T> = {};
    let timer: ReturnType<typeof setTimeout> | undefined;

    return (values: Partial<T>) => {
        pending = { ...pending, ...values };
        clearTimeout(timer);
        timer = setTimeout(() => {
            const body = pending as T;
            pending = {};
            send(body);
        }, wait);
    };
}
