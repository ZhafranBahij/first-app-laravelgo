import { Form, Link } from '@inertiajs/react';

import AuthField from '../../components/AuthField';
import AppLayout from '../../layouts/AppLayout';

export default function Register() {
    return (
        <AppLayout title="Register">
            <h1 className="text-xl font-semibold">Register</h1>

            <Form
                action="/register"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="flex max-w-sm flex-col gap-5"
            >
                {({ errors, processing }) => (
                    <>
                        <AuthField name="name" label="Name" autoComplete="name" error={errors.name} />
                        <AuthField name="email" label="Email" type="email" autoComplete="email" error={errors.email} />
                        <AuthField
                            name="password"
                            label="Password"
                            type="password"
                            autoComplete="new-password"
                            error={errors.password}
                        />
                        <AuthField
                            name="password_confirmation"
                            label="Confirm password"
                            type="password"
                            autoComplete="new-password"
                            error={errors.password_confirmation}
                        />

                        <div className="flex items-center gap-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:bg-black disabled:opacity-50 dark:bg-[#EDEDEC] dark:text-[#1b1b18] dark:hover:bg-white"
                            >
                                Register
                            </button>
                            <Link href="/login" className="text-sm text-[#706f6c] hover:underline dark:text-[#A1A09A]">
                                Already registered? Log in
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
