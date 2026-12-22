interface AppItem {
    id: string;
    name: string;
    launch_url: string;
}

interface Props {
    csrfToken: string;
    user: { name: string; email: string };
    apps: AppItem[];
}

export default function Dashboard({ csrfToken, user, apps }: Props) {
    return (
        <main className="mx-auto min-h-screen max-w-2xl p-8 text-slate-900">
            <header className="mb-8 flex items-center justify-between">
                <div>
                    <h1 className="text-xl font-semibold">Portal dashboard</h1>
                    <p className="text-sm text-slate-600">
                        {user.name} &middot; {user.email}
                    </p>
                </div>
                <form method="post" action="/logout">
                    <input type="hidden" name="_token" value={csrfToken} />
                    <button type="submit" className="rounded border border-slate-300 px-3 py-1.5 text-sm">
                        Sign out
                    </button>
                </form>
            </header>

            <h2 className="mb-3 text-sm font-medium uppercase tracking-wide text-slate-500">Your apps</h2>
            {apps.length === 0 ? (
                <p className="text-slate-600">You have no assigned apps.</p>
            ) : (
                <ul className="space-y-3">
                    {apps.map((app) => (
                        <li key={app.id} className="flex items-center justify-between rounded-lg bg-white p-4 shadow">
                            <span className="font-medium">{app.name}</span>
                            <a
                                href={app.launch_url}
                                className="rounded bg-slate-900 px-3 py-1.5 text-sm font-medium text-white"
                            >
                                Open {app.name}
                            </a>
                        </li>
                    ))}
                </ul>
            )}
        </main>
    );
}
