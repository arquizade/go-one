interface Props {
    csrfToken: string;
    client: { id: string; name: string } | null;
    confirmation: string;
    confirmUrl: string;
}

export default function Logout({ csrfToken, client, confirmation, confirmUrl }: Props) {
    return (
        <main className="flex min-h-screen items-center justify-center bg-slate-50 p-6 text-slate-900">
            <div className="w-full max-w-md rounded-lg bg-white p-8 shadow">
                <h1 className="mb-2 text-xl font-semibold">Sign out?</h1>
                <p className="mb-6 text-sm text-slate-600">
                    {client ? `${client.name} asks to end your portal session.` : 'End your portal session.'}
                </p>
                <form method="post" action={confirmUrl}>
                    <input type="hidden" name="_token" value={csrfToken} />
                    <input type="hidden" name="confirmation" value={confirmation} />
                    <button type="submit" className="w-full rounded bg-slate-900 px-4 py-2 font-medium text-white">
                        Sign out
                    </button>
                </form>
            </div>
        </main>
    );
}
