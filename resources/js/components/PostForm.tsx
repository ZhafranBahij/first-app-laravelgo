import { Form, Link } from '@inertiajs/react';

import type { Post } from '../types/post';

interface Props {
    action: string;
    method: 'post' | 'put';
    submitLabel: string;
    cancelHref: string;
    post?: Post;
}

export default function PostForm({ action, method, submitLabel, cancelHref, post }: Props) {
    return (
        <Form action={action} method={method} className="flex flex-col gap-5">
            {({ errors, processing }) => (
                <>
                    <div className="flex flex-col gap-1.5">
                        <label htmlFor="title" className="text-sm font-medium">
                            Title
                        </label>
                        <input
                            id="title"
                            name="title"
                            type="text"
                            defaultValue={post?.title ?? ''}
                            className="rounded-md border border-[#19140035] bg-white px-3 py-2 text-sm outline-none focus:border-[#1b1b18] dark:border-[#3E3E3A] dark:bg-[#161615] dark:focus:border-[#EDEDEC]"
                        />
                        {errors.title && <p className="text-sm text-red-600">{errors.title}</p>}
                    </div>

                    <div className="flex flex-col gap-1.5">
                        <label htmlFor="description" className="text-sm font-medium">
                            Description{' '}
                            <span className="font-normal text-[#706f6c] dark:text-[#A1A09A]">(optional)</span>
                        </label>
                        <textarea
                            id="description"
                            name="description"
                            rows={6}
                            defaultValue={post?.description ?? ''}
                            className="rounded-md border border-[#19140035] bg-white px-3 py-2 text-sm outline-none focus:border-[#1b1b18] dark:border-[#3E3E3A] dark:bg-[#161615] dark:focus:border-[#EDEDEC]"
                        />
                        {errors.description && <p className="text-sm text-red-600">{errors.description}</p>}
                    </div>

                    <div className="flex items-center gap-3">
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:bg-black disabled:opacity-50 dark:bg-[#EDEDEC] dark:text-[#1b1b18] dark:hover:bg-white"
                        >
                            {submitLabel}
                        </button>
                        <Link href={cancelHref} className="text-sm text-[#706f6c] hover:underline dark:text-[#A1A09A]">
                            Cancel
                        </Link>
                    </div>
                </>
            )}
        </Form>
    );
}
