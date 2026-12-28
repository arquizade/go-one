import { Form } from '@inertiajs/react';
import AuthLayout from '@/layouts/AuthLayout';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

interface Props {
    csrfToken: string;
    client: { id: string; name: string } | null;
    confirmation: string;
    confirmUrl: string;
}

export default function Logout({ csrfToken, client, confirmation, confirmUrl }: Props) {
    return (
        <AuthLayout className="max-w-md">
            <Card>
                <CardHeader>
                    <CardTitle>Sign out?</CardTitle>
                    <CardDescription>
                        {client ? `${client.name} asks to end your portal session.` : 'End your portal session.'}
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Form action={confirmUrl} method="post">
                        {({ processing }) => (
                            <>
                                <input type="hidden" name="_token" value={csrfToken} />
                                <input type="hidden" name="confirmation" value={confirmation} />
                                <Button type="submit" className="w-full" disabled={processing}>
                                    Sign out
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </AuthLayout>
    );
}
