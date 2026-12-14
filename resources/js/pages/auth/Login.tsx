import { Form, usePage } from '@inertiajs/react';

import GoogleButton from '@/components/GoogleButton';
import { Button, Field, Input, TextLink } from '@/components/ui';
import AuthLayout from '@/layouts/AuthLayout';

export default function Login({ googleLogin }: { googleLogin: boolean }) {
    const googleError = (usePage().props.errors as Record<string, string>).google;

    return (
        <AuthLayout title="ログイン" description="メールアドレスとパスワードを入力してください">
            <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-6">
                {({ errors, processing }) => (
                    <>
                        <Field label="メールアドレス" htmlFor="email" error={errors.email}>
                            <Input id="email" type="email" name="email" required autoFocus autoComplete="email" placeholder="email@example.com" />
                        </Field>
                        <Field
                            label={
                                <span className="flex items-center justify-between">
                                    パスワード
                                    <TextLink href="/forgot-password" className="text-xs font-normal">
                                        パスワードを忘れた方
                                    </TextLink>
                                </span>
                            }
                            htmlFor="password"
                            error={errors.password}
                        >
                            <Input id="password" type="password" name="password" required autoComplete="current-password" />
                        </Field>
                        <label className="flex items-center gap-2 text-sm">
                            <input type="checkbox" name="remember" value="1" />
                            ログインしたままにする
                        </label>
                        <Button type="submit" variant="primary" disabled={processing}>
                            ログイン
                        </Button>
                    </>
                )}
            </Form>

            {googleLogin && (
                <div className="grid gap-2">
                    <GoogleButton />
                    {googleError && <p className="text-sm text-red-600">{googleError}</p>}
                </div>
            )}

            <p className="text-center text-sm text-zinc-500">
                アカウントをお持ちでない方は <TextLink href="/register">新規登録</TextLink>
            </p>
        </AuthLayout>
    );
}
