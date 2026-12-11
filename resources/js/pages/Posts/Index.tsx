import { Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import type { Post } from '../../types/post';

interface Props {
    posts: Post[];
    can: { create: boolean };
}

export default function Index({ posts, can }: Props) {
    return (
        <AppLayout title="Posts">
            <div className="flex items-center justify-between">
                <h1 className="text-xl font-semibold">Posts</h1>
                {can.create && (
                    <Link
                        href="/posts/create"
                        className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:bg-black dark:bg-[#EDEDEC] dark:text-[#1b1b18] dark:hover:bg-white"
                    >
                        New post
                    </Link>
                )}
            </div>

            {posts.length === 0 ? (
                <p className="rounded-md border border-dashed border-[#19140035] px-4 py-10 text-center text-sm text-[#706f6c] dark:border-[#3E3E3A] dark:text-[#A1A09A]">
                    No posts yet.
                </p>
            ) : (
                <ul className="flex flex-col divide-y divide-[#19140035] rounded-md border border-[#19140035] dark:divide-[#3E3E3A] dark:border-[#3E3E3A]">
                    {posts.map((post) => (
                        <li key={post.id}>
                            <Link
                                href={`/posts/${post.id}`}
                                className="flex flex-col gap-1 px-4 py-3 hover:bg-black/[0.03] dark:hover:bg-white/[0.04]"
                            >
                                <span className="font-medium">{post.title}</span>
                                <span className="text-xs text-[#706f6c] dark:text-[#A1A09A]">
                                    by {post.user?.name ?? 'Guest'}
                                </span>
                                {post.description && (
                                    <span className="line-clamp-2 text-sm text-[#706f6c] dark:text-[#A1A09A]">
                                        {post.description}
                                    </span>
                                )}
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
