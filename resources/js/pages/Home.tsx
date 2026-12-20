import { usePage } from '@inertiajs/react';
import AppLayout from '../layouts/AppLayout';
import type { SharedProps } from '../types';

export default function Home() {
    const { props } = usePage<SharedProps>();
    const user = props.auth.user;

    return (
        <AppLayout>
            <section className="max-w-2xl">
                <h1 className="text-2xl font-semibold tracking-tight text-ink">
                    欢迎回来{user ? `，${user.name}` : ''}
                </h1>
                <p className="mt-3 text-sm leading-6 text-ink-muted">
                    运维平台后台已就绪。主机管理功能即将上线，届时可以通过左侧导航管理公司服务器资产。
                </p>
            </section>
        </AppLayout>
    );
}
