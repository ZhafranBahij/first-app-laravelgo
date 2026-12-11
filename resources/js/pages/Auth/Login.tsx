import { Form, Link } from '@inertiajs/react';

import AuthField from '../../components/AuthField';
import AppLayout from '../../layouts/AppLayout';

export default function Login() {
    return (
        <AppLayout title="Log in">
            <h1 className="text-xl font-semibold">Log in</h1>

            <Form action="/login" method="post" resetOnError={['password']} className="flex max-w-sm flex-col gap-5">
                {({ errors, processing }) => (
                    <>
                        <AuthField name="email" label="Email" type="email" autoComplete="email" error={errors.email} />
                        <AuthField
                            name="password"
                            label="Password"
                            type="password"
                            autoComplete="current-password"
                            error={errors.password}
                        />

                        <label className="flex items-center gap-2 text-sm">
                            <input type="checkbox" name="remember" value="1" />
                            Remember me
                        </label>

                        <div className="flex items-center gap-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:bg-black disabled:opacity-50 dark:bg-[#EDEDEC] dark:text-[#1b1b18] dark:hover:bg-white"
                            >
                                Log in
                            </button>
                            <Link
                                href="/register"
                                className="text-sm text-[#706f6c] hover:underline dark:text-[#A1A09A]"
                            >
                                Don't have an account? Register
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
