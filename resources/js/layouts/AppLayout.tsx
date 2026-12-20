import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import type { SharedProps, UserRole } from '../types';

// 角色在界面上的中文名称；数据库的 CHECK 约束保证只会出现这两种角色。
const roleLabels: Record<UserRole, string> = {
    admin: '管理员',
    viewer: '只读用户',
};

const navigation = [{ href: '/hosts', label: '主机管理' }];

function isCurrent(url: string, href: string): boolean {
    return url === href || url.startsWith(`${href}/`) || url.startsWith(`${href}?`);
}

function ServerIcon() {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.75"
            strokeLinecap="round"
            strokeLinejoin="round"
            className="size-4 shrink-0"
            aria-hidden="true"
        >
            <rect x="3" y="4" width="18" height="6" rx="2" />
            <rect x="3" y="14" width="18" height="6" rx="2" />
            <path d="M7 7h.01M7 17h.01" />
        </svg>
    );
}

interface AppLayoutProps {
    children: ReactNode;
}

export default function AppLayout({ children }: AppLayoutProps) {
    const { props, url } = usePage<SharedProps>();
    const user = props.auth.user;
    const initial = user ? (user.name.trim() || user.email).slice(0, 1).toUpperCase() : '';

    return (
        <div className="min-h-screen bg-canvas text-ink">
            {/* 左侧固定侧边栏：窄屏收起，改由顶栏保留品牌和导航入口。 */}
            <aside className="fixed inset-y-0 left-0 z-20 hidden w-60 flex-col border-r border-line bg-surface md:flex">
                <div className="flex h-16 items-center border-b border-line px-5">
                    <Link
                        href="/"
                        className="inline-flex items-center gap-2.5 rounded-md focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                    >
                        <span
                            aria-hidden="true"
                            className="flex size-8 shrink-0 items-center justify-center rounded-md bg-accent text-sm font-semibold text-on-accent"
                        >
                            运
                        </span>
                        <span className="text-base font-semibold tracking-tight">运维平台</span>
                    </Link>
                </div>

                <nav aria-label="主导航" className="flex-1 px-3 py-4">
                    <p className="px-3 pb-2 text-xs font-medium text-ink-muted">平台导航</p>
                    <ul className="space-y-1">
                        {navigation.map((item) => {
                            const active = isCurrent(url, item.href);

                            return (
                                <li key={item.href}>
                                    <Link
                                        href={item.href}
                                        aria-current={active ? 'page' : undefined}
                                        className={`flex items-center gap-2.5 rounded-md px-3 py-2 text-sm font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent ${
                                            active
                                                ? 'bg-surface-selected text-accent'
                                                : 'text-ink-muted hover:bg-canvas hover:text-ink'
                                        }`}
                                    >
                                        <ServerIcon />
                                        {item.label}
                                    </Link>
                                </li>
                            );
                        })}
                    </ul>
                </nav>
            </aside>

            <div className="flex min-h-screen flex-col md:pl-60">
                <header className="sticky top-0 z-10 flex h-16 items-center justify-between gap-4 border-b border-line bg-surface px-4 md:px-8">
                    <div className="flex items-center gap-3 md:hidden">
                        <Link
                            href="/"
                            className="rounded-md text-sm font-semibold tracking-tight focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                        >
                            运维平台
                        </Link>
                        {navigation.map((item) => {
                            const active = isCurrent(url, item.href);

                            return (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    aria-current={active ? 'page' : undefined}
                                    className={`rounded-md px-2 py-1 text-sm font-medium focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent ${
                                        active ? 'bg-surface-selected text-accent' : 'text-ink-muted hover:text-ink'
                                    }`}
                                >
                                    {item.label}
                                </Link>
                            );
                        })}
                    </div>

                    <div className="ml-auto flex items-center gap-3 sm:gap-4">
                        {user && (
                            <div className="flex min-w-0 items-center gap-2.5">
                                <span
                                    aria-hidden="true"
                                    className="hidden size-8 shrink-0 items-center justify-center rounded-full bg-surface-selected text-xs font-semibold text-accent sm:flex"
                                >
                                    {initial}
                                </span>
                                <div className="min-w-0">
                                    <p className="max-w-32 truncate text-sm leading-5 font-medium text-ink">
                                        {user.name}
                                    </p>
                                    <p className="text-xs leading-4 text-ink-muted">{roleLabels[user.role]}</p>
                                </div>
                            </div>
                        )}
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="inline-flex h-9 shrink-0 items-center rounded-md border border-line bg-surface px-3 text-sm font-medium text-ink transition-colors hover:bg-canvas focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                        >
                            退出登录
                        </Link>
                    </div>
                </header>

                <main className="flex-1 px-4 py-6 md:px-8 md:py-8">{children}</main>
            </div>
        </div>
    );
}
