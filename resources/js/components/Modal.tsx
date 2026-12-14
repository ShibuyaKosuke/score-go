import { useEffect, useRef, type ReactNode } from 'react';

import { cx } from './ui';

// ネイティブの <dialog>。Esc や背景のクリックで閉じたときも onClose を呼ぶ...
export default function Modal({ open, onClose, className, children }: { open: boolean; onClose: () => void; className?: string; children: ReactNode }) {
    const ref = useRef<HTMLDialogElement>(null);

    useEffect(() => {
        const dialog = ref.current;
        if (!dialog) return;
        if (open && !dialog.open) dialog.showModal();
        if (!open && dialog.open) dialog.close();
    }, [open]);

    return (
        <dialog
            ref={ref}
            onClose={onClose}
            onClick={(e) => e.target === ref.current && onClose()}
            className={cx(
                'm-auto w-full rounded-xl border border-zinc-200 bg-white p-6 text-zinc-800 shadow-xl backdrop:bg-black/50 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-100',
                className,
            )}
        >
            {children}
        </dialog>
    );
}
