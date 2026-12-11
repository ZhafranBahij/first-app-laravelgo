import PostForm from '../../components/PostForm';
import AppLayout from '../../layouts/AppLayout';

export default function Create() {
    return (
        <AppLayout title="New post">
            <h1 className="text-xl font-semibold">New post</h1>

            <PostForm action="/posts" method="post" submitLabel="Create post" cancelHref="/posts" />
        </AppLayout>
    );
}
