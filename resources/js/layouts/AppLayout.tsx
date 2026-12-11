import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { SharedProps } from '../types/auth';

interface Props {
    title: string;
    children: ReactNode;
}

export default function AppLayout({ title, children }: Props) {
    const page = usePage<SharedProps>();
    const { toast } = page.flash;
    const { user } = page.props.auth;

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

                        <div className="ml-auto flex items-center gap-4">
                            {user ? (
                                <>
                                    <span className="text-[#706f6c] dark:text-[#A1A09A]">{user.name}</span>
                                    <Link
                                        href="/logout"
                                        method="post"
                                        as="button"
                                        className="text-[#706f6c] hover:text-[#1b1b18] dark:text-[#A1A09A] dark:hover:text-white"
                                    >
                                        Log out
                                    </Link>
                                </>
                            ) : (
                                <>
                                    <Link
                                        href="/login"
                                        className="text-[#706f6c] hover:text-[#1b1b18] dark:text-[#A1A09A] dark:hover:text-white"
                                    >
                                        Log in
                                    </Link>
                                    <Link
                                        href="/register"
                                        className="text-[#706f6c] hover:text-[#1b1b18] dark:text-[#A1A09A] dark:hover:text-white"
                                    >
                                        Register
                                    </Link>
                                </>
                            )}
                        </div>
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
