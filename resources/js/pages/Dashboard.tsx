import AppLayout from '@/layouts/AppLayout';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';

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
        <AppLayout csrfToken={csrfToken} user={user}>
            <h1 className="mb-6 text-xl font-semibold">Your apps</h1>
            {apps.length === 0 ? (
                <p className="text-muted-foreground">You have no assigned apps.</p>
            ) : (
                <ul className="space-y-3">
                    {apps.map((app) => (
                        <li key={app.id}>
                            <Card>
                                <CardContent className="flex items-center justify-between gap-4">
                                    <span className="font-medium">{app.name}</span>
                                    <Button asChild size="sm">
                                        <a href={app.launch_url}>Open {app.name}</a>
                                    </Button>
                                </CardContent>
                            </Card>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
