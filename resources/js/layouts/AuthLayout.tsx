import type { ReactNode } from 'react';
import { cn } from '@/lib/utils';

interface Props {
    children: ReactNode;
    className?: string;
}

export default function AuthLayout({ children, className }: Props) {
    return (
        <main className="flex min-h-screen items-center justify-center bg-muted p-6 text-foreground">
            <div className={cn('w-full max-w-sm', className)}>{children}</div>
        </main>
    );
}
