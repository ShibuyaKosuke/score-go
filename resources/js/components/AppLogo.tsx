import { Music } from 'lucide-react';

export default function AppLogo({ name }: { name: string }) {
    return (
        <>
            <span className="flex aspect-square size-8 items-center justify-center rounded-md bg-zinc-800 text-white dark:bg-white dark:text-zinc-800">
                <Music size={18} aria-hidden />
            </span>
            <span className="ml-1 truncate leading-none font-semibold tracking-tight">{name}</span>
        </>
    );
}
