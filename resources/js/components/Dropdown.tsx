import { useEffect, useRef, useState, type ReactNode } from 'react';

import { cx } from './ui';

// ボタンの外側のクリックと Esc で閉じる小さなメニュー...
export default function Dropdown({
    trigger,
    children,
    align = 'end',
    className,
}: {
    trigger: (props: { open: boolean; toggle: () => void }) => ReactNode;
    children: ReactNode | ((close: () => void) => ReactNode);
    align?: 'start' | 'end';
    className?: string;
}) {
    const [open, setOpen] = useState(false);
    const ref = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (!open) return;

        const onClick = (event: MouseEvent) => {
            if (!ref.current?.contains(event.target as Node)) setOpen(false);
        };
        const onKey = (event: KeyboardEvent) => {
            if (event.key === 'Escape') setOpen(false);
        };

        document.addEventListener('mousedown', onClick);
        document.addEventListener('keydown', onKey);

        return () => {
            document.removeEventListener('mousedown', onClick);
            document.removeEventListener('keydown', onKey);
        };
    }, [open]);

    const close = () => setOpen(false);

    return (
        <div className="relative" ref={ref}>
            {trigger({ open, toggle: () => setOpen(!open) })}
            {open && (
                <div
                    className={cx(
                        'absolute top-full z-30 mt-1 min-w-48 rounded-lg border border-zinc-200 bg-white p-1 shadow-lg dark:border-zinc-600 dark:bg-zinc-800',
                        align === 'end' ? 'right-0' : 'left-0',
                        className,
                    )}
                >
                    {typeof children === 'function' ? children(close) : children}
                </div>
            )}
        </div>
    );
}

export function MenuSeparator() {
    return <hr className="-mx-1 my-1 border-zinc-200 dark:border-zinc-600" />;
}

export const menuItem =
    'flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm text-zinc-800 hover:bg-zinc-100 dark:text-white dark:hover:bg-zinc-700';
