import { Monitor, Moon, Sun } from 'lucide-react';
import { useEffect, useState } from 'react';

import { cx } from '@/components/ui';
import SettingsLayout from '@/layouts/SettingsLayout';
import { currentAppearance, setAppearance, type Appearance as Mode } from '@/lib/appearance';

const modes: { value: Mode; label: string; icon: typeof Sun }[] = [
    { value: 'light', label: 'ライト', icon: Sun },
    { value: 'dark', label: 'ダーク', icon: Moon },
    { value: 'system', label: '端末に合わせる', icon: Monitor },
];

export default function Appearance() {
    const [mode, setMode] = useState<Mode>('system');

    useEffect(() => setMode(currentAppearance()), []);

    return (
        <SettingsLayout title="外観" description="画面の明るさを切り替えます">
            <div className="inline-flex w-fit rounded-lg bg-zinc-100 p-1 dark:bg-zinc-700" role="radiogroup">
                {modes.map((item) => (
                    <button
                        key={item.value}
                        type="button"
                        role="radio"
                        aria-checked={mode === item.value}
                        onClick={() => {
                            setAppearance(item.value);
                            setMode(item.value);
                        }}
                        className={cx(
                            'flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm',
                            mode === item.value && 'bg-white font-medium shadow-xs dark:bg-zinc-800',
                        )}
                    >
                        <item.icon size={16} aria-hidden />
                        {item.label}
                    </button>
                ))}
            </div>
        </SettingsLayout>
    );
}
