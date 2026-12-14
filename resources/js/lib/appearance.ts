export type Appearance = 'light' | 'dark' | 'system';

const KEY = 'appearance';

// サーバー側でモジュールを評価するとき（SSR）は window が無いので、何もしない...
const inBrowser = typeof window !== 'undefined' && typeof window.localStorage !== 'undefined';

export function currentAppearance(): Appearance {
    const saved = inBrowser ? localStorage.getItem(KEY) : null;
    return saved === 'light' || saved === 'dark' ? saved : 'system';
}

export function applyAppearance(appearance: Appearance = currentAppearance()) {
    if (!inBrowser) return;
    const dark = appearance === 'dark' || (appearance === 'system' && matchMedia('(prefers-color-scheme: dark)').matches);
    document.documentElement.classList.toggle('dark', dark);
}

export function setAppearance(appearance: Appearance) {
    if (appearance === 'system') {
        localStorage.removeItem(KEY);
    } else {
        localStorage.setItem(KEY, appearance);
    }

    applyAppearance(appearance);
}
