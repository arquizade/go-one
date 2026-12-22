export default function AuthorizeExpired() {
    return (
        <main className="flex min-h-screen items-center justify-center bg-slate-50 p-6 text-slate-900">
            <div className="w-full max-w-md rounded-lg bg-white p-8 shadow">
                <h1 className="mb-2 text-xl font-semibold">This request expired</h1>
                <p className="text-sm text-slate-600">Go back to the app and try to sign in again.</p>
            </div>
        </main>
    );
}
