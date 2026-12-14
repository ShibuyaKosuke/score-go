import { Link } from '@inertiajs/react';
import type { LucideIcon } from 'lucide-react';
import type { ButtonHTMLAttributes, InputHTMLAttributes, ReactNode, SelectHTMLAttributes, TextareaHTMLAttributes } from 'react';

const cx = (...classes: (string | false | null | undefined)[]) => classes.filter(Boolean).join(' ');

export { cx };

type Variant = 'primary' | 'filled' | 'outline' | 'ghost' | 'subtle' | 'danger';
type Size = 'xs' | 'sm' | 'md';

const variants: Record<Variant, string> = {
    primary: 'bg-zinc-800 text-white hover:bg-zinc-700 dark:bg-white dark:text-zinc-800 dark:hover:bg-zinc-200',
    filled: 'bg-zinc-100 text-zinc-800 hover:bg-zinc-200 dark:bg-zinc-700 dark:text-white dark:hover:bg-zinc-600',
    outline:
        'border border-zinc-300 bg-white text-zinc-800 hover:bg-zinc-50 dark:border-zinc-600 dark:bg-zinc-800 dark:text-white dark:hover:bg-zinc-700',
    ghost: 'text-zinc-700 hover:bg-zinc-100 dark:text-zinc-200 dark:hover:bg-zinc-700',
    subtle: 'text-zinc-500 hover:bg-zinc-100 hover:text-zinc-800 dark:text-zinc-400 dark:hover:bg-zinc-700',
    danger: 'bg-red-600 text-white hover:bg-red-500',
};

const sizes: Record<Size, string> = {
    xs: 'h-6 gap-1 px-2 text-xs',
    sm: 'h-8 gap-1.5 px-3 text-sm',
    md: 'h-10 gap-2 px-4 text-sm',
};

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
    variant?: Variant;
    size?: Size;
    icon?: LucideIcon;
    iconTrailing?: LucideIcon;
    href?: string;
    method?: 'get' | 'post' | 'put' | 'patch' | 'delete';
    external?: boolean;
};

export function Button({
    variant = 'outline',
    size = 'md',
    icon: Icon,
    iconTrailing: Trailing,
    href,
    method,
    external,
    className,
    children,
    type = 'button',
    ...props
}: ButtonProps) {
    const classes = cx(
        'inline-flex shrink-0 items-center justify-center rounded-lg font-medium whitespace-nowrap transition disabled:cursor-default disabled:opacity-60',
        variants[variant],
        sizes[size],
        className,
    );
    const iconSize = size === 'md' ? 18 : size === 'sm' ? 16 : 14;
    const content = (
        <>
            {Icon && <Icon size={iconSize} aria-hidden />}
            {children}
            {Trailing && <Trailing size={iconSize} aria-hidden />}
        </>
    );

    if (href && external) {
        return (
            <a href={href} className={classes} aria-label={props['aria-label']}>
                {content}
            </a>
        );
    }

    if (href) {
        return (
            <Link
                href={href}
                method={method}
                as={method && method !== 'get' ? 'button' : undefined}
                className={classes}
                aria-label={props['aria-label']}
            >
                {content}
            </Link>
        );
    }

    return (
        <button type={type} className={classes} {...props}>
            {content}
        </button>
    );
}

const control =
    'w-full rounded-lg border border-zinc-300 bg-white px-3 py-2 text-sm shadow-xs outline-none focus:ring-2 focus:ring-zinc-800 focus:ring-offset-1 disabled:opacity-60 dark:border-zinc-600 dark:bg-zinc-800 dark:focus:ring-white';

export function Input({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
    return <input className={cx(control, className)} {...props} />;
}

export function Textarea({ className, ...props }: TextareaHTMLAttributes<HTMLTextAreaElement>) {
    return <textarea className={cx(control, className)} {...props} />;
}

export function Select({ className, ...props }: SelectHTMLAttributes<HTMLSelectElement>) {
    return <select className={cx(control, 'pr-8', className)} {...props} />;
}

export function Field({
    label,
    htmlFor,
    error,
    description,
    children,
    className,
}: {
    label?: ReactNode;
    htmlFor?: string;
    error?: string;
    description?: ReactNode;
    children: ReactNode;
    className?: string;
}) {
    return (
        <div className={cx('grid gap-2', className)}>
            {label && (
                <label htmlFor={htmlFor} className="text-sm leading-tight font-medium">
                    {label}
                </label>
            )}
            {children}
            {description && <p className="text-xs text-zinc-500">{description}</p>}
            {error && (
                <p className="text-sm font-medium text-red-600 dark:text-red-400" role="alert">
                    {error}
                </p>
            )}
        </div>
    );
}

export function Heading({
    level = 2,
    size = 'base',
    className,
    children,
}: {
    level?: 1 | 2 | 3;
    size?: 'base' | 'lg' | 'xl';
    className?: string;
    children: ReactNode;
}) {
    const Tag = `h${level}` as const;
    const sizeClass = { base: 'text-base', lg: 'text-lg', xl: 'text-2xl' }[size];

    return <Tag className={cx('font-semibold text-zinc-800 dark:text-white', sizeClass, className)}>{children}</Tag>;
}

export function Text({ className, children }: { className?: string; children: ReactNode }) {
    return <p className={cx('text-sm text-zinc-500 dark:text-zinc-400', className)}>{children}</p>;
}

export function Badge({ color = 'zinc', children }: { color?: 'zinc' | 'amber' | 'green' | 'red' | 'blue'; children: ReactNode }) {
    const colors = {
        zinc: 'bg-zinc-100 text-zinc-700 dark:bg-zinc-700 dark:text-zinc-200',
        amber: 'bg-amber-100 text-amber-800 dark:bg-amber-900/50 dark:text-amber-200',
        green: 'bg-green-100 text-green-800 dark:bg-green-900/50 dark:text-green-200',
        red: 'bg-red-100 text-red-800 dark:bg-red-900/50 dark:text-red-200',
        blue: 'bg-blue-100 text-blue-800 dark:bg-blue-900/50 dark:text-blue-200',
    };

    return (
        <span className={cx('inline-flex shrink-0 items-center rounded-md px-1.5 py-0.5 text-xs font-medium', colors[color])}>
            {children}
        </span>
    );
}

export function Callout({
    variant = 'info',
    icon: Icon,
    heading,
    children,
    className,
}: {
    variant?: 'info' | 'success' | 'warning' | 'danger';
    icon?: LucideIcon;
    heading: ReactNode;
    children?: ReactNode;
    className?: string;
}) {
    const colors = {
        info: 'border-zinc-200 bg-zinc-50 text-zinc-800 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100',
        success: 'border-green-200 bg-green-50 text-green-800 dark:border-green-900 dark:bg-green-950 dark:text-green-200',
        warning: 'border-amber-200 bg-amber-50 text-amber-800 dark:border-amber-900 dark:bg-amber-950 dark:text-amber-200',
        danger: 'border-red-200 bg-red-50 text-red-800 dark:border-red-900 dark:bg-red-950 dark:text-red-200',
    };

    return (
        <div className={cx('flex gap-2 rounded-lg border px-4 py-3 text-sm', colors[variant], className)} role="status">
            {Icon && <Icon size={18} className="mt-0.5 shrink-0" aria-hidden />}
            <div className="grid gap-1">
                <div className="font-medium">{heading}</div>
                {children && <div>{children}</div>}
            </div>
        </div>
    );
}

export function TextLink({ href, className, children }: { href: string; className?: string; children: ReactNode }) {
    return (
        <Link href={href} className={cx('underline decoration-zinc-400 underline-offset-2 hover:decoration-current', className)}>
            {children}
        </Link>
    );
}
