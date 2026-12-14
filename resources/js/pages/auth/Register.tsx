import { Form } from '@inertiajs/react';

import GoogleButton from '@/components/GoogleButton';
import { Button, Field, Input, TextLink } from '@/components/ui';
import AuthLayout from '@/layouts/AuthLayout';

export default function Register({ googleLogin }: { googleLogin: boolean }) {
    return (
        <AuthLayout title="新規登録" description="アカウントを作成します">
            <Form action="/register" method="post" resetOnError={['password', 'password_confirmation']} className="flex flex-col gap-6">
                {({ errors, processing }) => (
                    <>
                        <Field label="名前" htmlFor="name" error={errors.name}>
                            <Input id="name" name="name" required autoFocus autoComplete="name" />
                        </Field>
                        <Field label="メールアドレス" htmlFor="email" error={errors.email}>
                            <Input id="email" type="email" name="email" required autoComplete="email" placeholder="email@example.com" />
                        </Field>
                        <Field label="パスワード" htmlFor="password" error={errors.password} description="8文字以上">
                            <Input id="password" type="password" name="password" required autoComplete="new-password" />
                        </Field>
                        <Field label="パスワード（確認）" htmlFor="password_confirmation" error={errors.password_confirmation}>
                            <Input id="password_confirmation" type="password" name="password_confirmation" required autoComplete="new-password" />
                        </Field>
                        <Button type="submit" variant="primary" disabled={processing}>
                            登録する
                        </Button>
                    </>
                )}
            </Form>

            {googleLogin && <GoogleButton label="Google で登録" />}

            <p className="text-center text-sm text-zinc-500">
                アカウントをお持ちの方は <TextLink href="/login">ログイン</TextLink>
            </p>
        </AuthLayout>
    );
}
