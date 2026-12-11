import { Head, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import PublicLayout from '@/layouts/PublicLayout';

export default function Login() {
    const form = useForm({ email: '', password: '', remember: false });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/login', { onFinish: () => form.reset('password') });
    };

    return (
        <PublicLayout title="Staff login">
            <Head title="Staff login" />
            <form
                onSubmit={submit}
                className="mx-auto mt-6 grid max-w-sm gap-4 rounded-2xl border border-stone-200 bg-white p-6"
            >
                <h1 className="text-xl font-bold">Shop staff login</h1>
                <label className="grid gap-1 text-sm font-medium">
                    Email
                    <input
                        type="email"
                        autoComplete="username"
                        value={form.data.email}
                        onChange={(e) => form.setData('email', e.target.value)}
                        className="rounded-lg border border-stone-300 px-3 py-2 font-normal"
                        required
                    />
                    {form.errors.email && <span className="text-xs text-red-600">{form.errors.email}</span>}
                </label>
                <label className="grid gap-1 text-sm font-medium">
                    Password
                    <input
                        type="password"
                        autoComplete="current-password"
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                        className="rounded-lg border border-stone-300 px-3 py-2 font-normal"
                        required
                    />
                    {form.errors.password && <span className="text-xs text-red-600">{form.errors.password}</span>}
                </label>
                <label className="flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={form.data.remember}
                        onChange={(e) => form.setData('remember', e.target.checked)}
                    />
                    Keep me logged in
                </label>
                <button
                    type="submit"
                    disabled={form.processing}
                    className="rounded-lg bg-ink-700 px-4 py-2.5 font-semibold text-white disabled:opacity-60"
                >
                    Log in
                </button>
            </form>
        </PublicLayout>
    );
}
