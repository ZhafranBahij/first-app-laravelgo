import { Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import type { Post } from '../../types/post';

interface Props {
    post: Post;
    can: {
        update: boolean;
        delete: boolean;
    };
}

export default function Show({ post, can }: Props) {
    return (
        <AppLayout title={post.title}>
            <Link href="/posts" className="text-sm text-[#706f6c] hover:underline dark:text-[#A1A09A]">
                ← All posts
            </Link>

            <article className="flex flex-col gap-3">
                <h1 className="text-2xl font-semibold">{post.title}</h1>
                <p className="text-xs text-[#706f6c] dark:text-[#A1A09A]">
                    by {post.user?.name ?? 'Guest'} · {new Date(post.created_at).toLocaleString()}
                </p>
                {post.description ? (
                    <p className="text-sm leading-relaxed whitespace-pre-line">{post.description}</p>
                ) : (
                    <p className="text-sm text-[#706f6c] italic dark:text-[#A1A09A]">No description.</p>
                )}
            </article>

            {(can.update || can.delete) && (
                <div className="flex items-center gap-3">
                    {can.update && (
                        <Link
                            href={`/posts/${post.id}/edit`}
                            className="rounded-md border border-[#19140035] px-4 py-2 text-sm font-medium hover:border-[#1b1b18] dark:border-[#3E3E3A] dark:hover:border-[#EDEDEC]"
                        >
                            Edit
                        </Link>
                    )}
                    {can.delete && (
                        <Link
                            href={`/posts/${post.id}`}
                            method="delete"
                            as="button"
                            onBefore={() => confirm('Delete this post?')}
                            className="rounded-md border border-red-600/40 px-4 py-2 text-sm font-medium text-red-600 hover:bg-red-600/10"
                        >
                            Delete
                        </Link>
                    )}
                </div>
            )}
        </AppLayout>
    );
}
