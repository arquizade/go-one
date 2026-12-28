import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Button } from '@/components/ui/button';

interface Props {
    csrfToken: string;
    user: { name: string; email: string };
    children: ReactNode;
}

export default function AppLayout({ csrfToken, user, children }: Props) {
    return (
        <div className="min-h-screen bg-muted text-foreground">
            <header className="bg-[#0f141a] text-white">
                <div className="mx-auto flex max-w-4xl items-center justify-between gap-4 px-6 py-3">
                    <span className="text-sm font-semibold">Portal</span>
                    <div className="flex items-center gap-4">
                        <span className="text-sm text-[#c6c6cd]">
                            {user.name} &middot; {user.email}
                        </span>
                        <Form action="/logout" method="post">
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="_token" value={csrfToken} />
                                    <Button
                                        type="submit"
                                        variant="outline"
                                        size="sm"
                                        disabled={processing}
                                        className="border-[#414d5c] bg-transparent text-white hover:bg-white/10 hover:text-white"
                                    >
                                        Sign out
                                    </Button>
                                </>
                            )}
                        </Form>
                    </div>
                </div>
            </header>
            <main className="mx-auto max-w-2xl p-8">{children}</main>
        </div>
    );
}
