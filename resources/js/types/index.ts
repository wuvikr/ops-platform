export type UserRole = 'admin' | 'viewer';

export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    role: UserRole;
    created_at: string;
    updated_at: string;
}

/** 所有 Inertia 页面都会收到的共享属性，对应 bootstrap/app.go 里的 share。 */
export type SharedProps = {
    name: string;
    status: string | null;
    auth: {
        user: User | null;
    };
};
