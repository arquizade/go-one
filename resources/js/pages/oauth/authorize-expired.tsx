import AuthLayout from '@/layouts/AuthLayout';
import { Card, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

export default function AuthorizeExpired() {
    return (
        <AuthLayout className="max-w-md">
            <Card>
                <CardHeader>
                    <CardTitle>This request expired</CardTitle>
                    <CardDescription>Go back to the app and try to sign in again.</CardDescription>
                </CardHeader>
            </Card>
        </AuthLayout>
    );
}
