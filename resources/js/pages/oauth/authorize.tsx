interface Scope {
    id: string;
    description: string;
}

interface Props {
    client: { id: string; name: string; redirectHost: string };
    scopes: Scope[];
    authToken: string;
    csrfToken: string;
    approveUrl: string;
    denyUrl: string;
}

export default function Authorize({ client, scopes, authToken, csrfToken, approveUrl, denyUrl }: Props) {
    return (
        <main className="flex min-h-screen items-center justify-center bg-slate-50 p-6 text-slate-900">
            <div className="w-full max-w-md rounded-lg bg-white p-8 shadow">
                <h1 className="mb-2 text-xl font-semibold">Authorize {client.name}</h1>
                <p className="mb-6 text-sm text-slate-600">
                    {client.name} wants to sign you in and return you to {client.redirectHost}.
                </p>

                <h2 className="mb-2 text-sm font-medium uppercase tracking-wide text-slate-500">Permissions</h2>
                <ul className="mb-6 list-disc space-y-1 pl-5 text-sm">
                    {scopes.map((scope) => (
                        <li key={scope.id}>{scope.description}</li>
                    ))}
                </ul>

                <div className="flex gap-3">
                    <form method="post" action={approveUrl} className="flex-1">
                        <input type="hidden" name="_token" value={csrfToken} />
                        <input type="hidden" name="auth_token" value={authToken} />
                        <button type="submit" className="w-full rounded bg-slate-900 px-4 py-2 font-medium text-white">
                            Approve
                        </button>
                    </form>
                    <form method="post" action={denyUrl} className="flex-1">
                        <input type="hidden" name="_token" value={csrfToken} />
                        <input type="hidden" name="auth_token" value={authToken} />
                        <button type="submit" className="w-full rounded border border-slate-300 px-4 py-2 font-medium">
                            Deny
                        </button>
                    </form>
                </div>
            </div>
        </main>
    );
}
