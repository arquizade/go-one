import { usePage } from '@inertiajs/react';

interface Props {
    csrfToken: string;
}

export default function Login({ csrfToken }: Props) {
    const { errors } = usePage<{ errors: Record<string, string> }>().props;

    return (
        <main className="flex min-h-screen items-center justify-center bg-slate-50 p-6 text-slate-900">
            <form method="post" action="/login" className="w-full max-w-sm rounded-lg bg-white p-8 shadow">
                <h1 className="mb-6 text-xl font-semibold">Sign in to the portal</h1>
                <input type="hidden" name="_token" value={csrfToken} />

                <label className="mb-4 block text-sm">
                    <span className="mb-1 block font-medium">Email</span>
                    <input
                        type="email"
                        name="email"
                        required
                        autoFocus
                        autoComplete="username"
                        className="w-full rounded border border-slate-300 px-3 py-2"
                    />
                    {errors.email && <span className="mt-1 block text-sm text-red-600">{errors.email}</span>}
                </label>

                <label className="mb-4 block text-sm">
                    <span className="mb-1 block font-medium">Password</span>
                    <input
                        type="password"
                        name="password"
                        required
                        autoComplete="current-password"
                        className="w-full rounded border border-slate-300 px-3 py-2"
                    />
                    {errors.password && <span className="mt-1 block text-sm text-red-600">{errors.password}</span>}
                </label>

                <button type="submit" className="w-full rounded bg-slate-900 px-4 py-2 font-medium text-white">
                    Sign in
                </button>
            </form>
        </main>
    );
}
