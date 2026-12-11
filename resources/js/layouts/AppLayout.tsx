import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

interface Props {
    title: string;
    children: ReactNode;
}

export default function AppLayout({ title, children }: Props) {
    const { toast } = usePage().flash;

    return (
        <>
            <Head title={title} />

            <div className="min-h-screen bg-[#FDFDFC] text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <header className="border-b border-[#19140035] dark:border-[#3E3E3A]">
                    <nav className="mx-auto flex max-w-3xl items-center gap-6 px-6 py-4 text-sm">
                        <Link href="/" className="font-medium">
                            Laravel
                        </Link>
                        <Link
                            href="/posts"
                            className="text-[#706f6c] hover:text-[#1b1b18] dark:text-[#A1A09A] dark:hover:text-white"
                        >
                            Posts
                        </Link>
                    </nav>
                </header>

                <main className="mx-auto flex max-w-3xl flex-col gap-6 px-6 py-10">
                    {typeof toast === 'string' && (
                        <div
                            role="status"
                            className="rounded-md border border-green-600/30 bg-green-600/10 px-4 py-3 text-sm text-green-800 dark:text-green-300"
                        >
                            {toast}
                        </div>
                    )}

                    {children}
                </main>
            </div>
        </>
    );
}
