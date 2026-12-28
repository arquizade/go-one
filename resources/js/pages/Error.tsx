interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <main className="flex min-h-screen items-center justify-center bg-background px-6 text-foreground">
            <div className="flex items-center gap-4 text-muted-foreground">
                <span className="border-r border-border pr-4 text-lg font-medium text-foreground">{error.status}</span>
                <p className="text-sm">{error.message}</p>
            </div>
        </main>
    );
}
