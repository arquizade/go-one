import { Form } from '@inertiajs/react';
import AuthLayout from '@/layouts/AuthLayout';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

interface Props {
    csrfToken: string;
}

export default function Login({ csrfToken }: Props) {
    return (
        <AuthLayout>
            <Card>
                <CardHeader>
                    <CardTitle>Sign in to the portal</CardTitle>
                    <CardDescription>Use your portal account to continue.</CardDescription>
                </CardHeader>
                <CardContent>
                    <Form action="/login" method="post">
                        {({ processing, errors }) => (
                            <div className="space-y-4">
                                <input type="hidden" name="_token" value={csrfToken} />

                                <div className="space-y-2">
                                    <Label htmlFor="email">Email</Label>
                                    <Input
                                        id="email"
                                        type="email"
                                        name="email"
                                        required
                                        autoFocus
                                        autoComplete="username"
                                        aria-invalid={errors.email ? true : undefined}
                                    />
                                    {errors.email && <p className="text-sm text-destructive">{errors.email}</p>}
                                </div>

                                <div className="space-y-2">
                                    <Label htmlFor="password">Password</Label>
                                    <Input
                                        id="password"
                                        type="password"
                                        name="password"
                                        required
                                        autoComplete="current-password"
                                        aria-invalid={errors.password ? true : undefined}
                                    />
                                    {errors.password && <p className="text-sm text-destructive">{errors.password}</p>}
                                </div>

                                <Button type="submit" className="w-full" disabled={processing}>
                                    Sign in
                                </Button>
                            </div>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </AuthLayout>
    );
}
