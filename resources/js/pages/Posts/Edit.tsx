import PostForm from '../../components/PostForm';
import AppLayout from '../../layouts/AppLayout';
import type { Post } from '../../types/post';

interface Props {
    post: Post;
}

export default function Edit({ post }: Props) {
    return (
        <AppLayout title={`Edit: ${post.title}`}>
            <h1 className="text-xl font-semibold">Edit post</h1>

            <PostForm
                action={`/posts/${post.id}`}
                method="put"
                submitLabel="Save changes"
                cancelHref={`/posts/${post.id}`}
                post={post}
            />
        </AppLayout>
    );
}
