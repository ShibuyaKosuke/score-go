export type Appearance = 'light' | 'dark' | 'system';

const KEY = 'appearance';

export function currentAppearance(): Appearance {
    const saved = localStorage.getItem(KEY);
    return saved === 'light' || saved === 'dark' ? saved : 'system';
}

export function applyAppearance(appearance: Appearance = currentAppearance()) {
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
