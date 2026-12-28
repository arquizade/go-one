import { Form } from '@inertiajs/react';
import AuthLayout from '@/layouts/AuthLayout';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';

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
        <AuthLayout className="max-w-md">
            <Card>
                <CardHeader>
                    <CardTitle>Authorize {client.name}</CardTitle>
                    <CardDescription>
                        {client.name} wants to sign you in and return you to {client.redirectHost}.
                    </CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    <div>
                        <h2 className="mb-2 text-sm font-medium">Permissions</h2>
                        <ul className="list-disc space-y-1 pl-5 text-sm text-muted-foreground">
                            {scopes.map((scope) => (
                                <li key={scope.id}>{scope.description}</li>
                            ))}
                        </ul>
                    </div>

                    <Separator />

                    <div className="flex gap-3">
                        <Form action={approveUrl} method="post" className="flex-1">
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="_token" value={csrfToken} />
                                    <input type="hidden" name="auth_token" value={authToken} />
                                    <Button type="submit" className="w-full" disabled={processing}>
                                        Approve
                                    </Button>
                                </>
                            )}
                        </Form>
                        <Form action={denyUrl} method="post" className="flex-1">
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="_token" value={csrfToken} />
                                    <input type="hidden" name="auth_token" value={authToken} />
                                    <Button type="submit" variant="outline" className="w-full" disabled={processing}>
                                        Deny
                                    </Button>
                                </>
                            )}
                        </Form>
                    </div>
                </CardContent>
            </Card>
        </AuthLayout>
    );
}
