import type { User } from './auth';

export interface Post {
    id: number;
    user_id: number | null;
    title: string;
    description: string | null;
    created_at: string;
    updated_at: string;
    user?: User;
}
