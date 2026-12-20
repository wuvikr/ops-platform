import { Form } from '@inertiajs/react';

interface LoginFormData {
    email: string;
    password: string;
    remember: boolean;
}

const inputBase =
    'block w-full rounded-md border bg-surface px-3 py-2 text-sm text-ink placeholder:text-ink-muted/60 transition-colors focus:ring-2 focus:outline-none';

function fieldClass(hasError: boolean): string {
    return `${inputBase} ${
        hasError
            ? 'border-red-500 focus:border-red-500 focus:ring-red-500/20'
            : 'border-line focus:border-accent focus:ring-accent/20'
    }`;
}

export default function Login() {
    return (
        <main className="flex min-h-screen items-center justify-center bg-canvas px-4 py-12 text-ink">
            <div className="w-full max-w-sm">
                <div className="mb-8 flex flex-col items-center text-center">
                    <span
                        aria-hidden="true"
                        className="flex size-11 items-center justify-center rounded-lg bg-accent text-lg font-semibold text-on-accent"
                    >
                        运
                    </span>
                    <h1 className="mt-4 text-2xl font-semibold tracking-tight">登录运维平台</h1>
                    <p className="mt-1.5 text-sm text-ink-muted">使用管理员分配的账号登录后台</p>
                </div>

                <div className="rounded-lg border border-line bg-surface p-6 sm:p-8">
                    <Form<LoginFormData> action="/login" method="post" noValidate className="space-y-5">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label htmlFor="email" className="block text-sm font-medium text-ink">
                                        邮箱
                                    </label>
                                    <input
                                        id="email"
                                        name="email"
                                        type="email"
                                        autoComplete="username"
                                        placeholder="name@company.com"
                                        required
                                        aria-invalid={errors.email ? true : undefined}
                                        aria-describedby={errors.email ? 'email-error' : undefined}
                                        className={`mt-1.5 ${fieldClass(Boolean(errors.email))}`}
                                    />
                                    {errors.email && (
                                        <p id="email-error" className="mt-1.5 text-sm text-red-600">
                                            {errors.email}
                                        </p>
                                    )}
                                </div>

                                <div>
                                    <label htmlFor="password" className="block text-sm font-medium text-ink">
                                        密码
                                    </label>
                                    <input
                                        id="password"
                                        name="password"
                                        type="password"
                                        autoComplete="current-password"
                                        placeholder="请输入密码"
                                        required
                                        aria-invalid={errors.password ? true : undefined}
                                        aria-describedby={errors.password ? 'password-error' : undefined}
                                        className={`mt-1.5 ${fieldClass(Boolean(errors.password))}`}
                                    />
                                    {errors.password && (
                                        <p id="password-error" className="mt-1.5 text-sm text-red-600">
                                            {errors.password}
                                        </p>
                                    )}
                                </div>

                                <label
                                    htmlFor="remember"
                                    className="flex w-fit cursor-pointer items-center gap-2 text-sm text-ink-muted"
                                >
                                    <input
                                        id="remember"
                                        name="remember"
                                        type="checkbox"
                                        className="size-4 rounded border-line accent-accent focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                                    />
                                    记住我
                                </label>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="inline-flex h-10 w-full items-center justify-center rounded-md bg-accent px-4 text-sm font-medium text-on-accent transition-colors hover:bg-accent-strong focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent disabled:cursor-not-allowed disabled:opacity-60"
                                >
                                    {processing ? '登录中…' : '登录'}
                                </button>
                            </>
                        )}
                    </Form>
                </div>

                <p className="mt-6 text-center text-xs text-ink-muted">还没有账号？请联系管理员开通。</p>
            </div>
        </main>
    );
}
