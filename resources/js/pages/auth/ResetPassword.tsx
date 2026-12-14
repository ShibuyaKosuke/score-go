import { Form } from '@inertiajs/react';

import { Button, Field, Input } from '@/components/ui';
import AuthLayout from '@/layouts/AuthLayout';

export default function ResetPassword({ token, email }: { token: string; email: string }) {
    return (
        <AuthLayout title="新しいパスワード" description="新しいパスワードを入力してください">
            <Form action="/reset-password" method="post" resetOnError={['password', 'password_confirmation']} className="flex flex-col gap-6">
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="token" value={token} />
                        <Field label="メールアドレス" htmlFor="email" error={errors.email}>
                            <Input id="email" type="email" name="email" defaultValue={email} readOnly autoComplete="username" />
                        </Field>
                        <Field label="パスワード" htmlFor="password" error={errors.password}>
                            <Input id="password" type="password" name="password" required autoFocus autoComplete="new-password" />
                        </Field>
                        <Field label="パスワード（確認）" htmlFor="password_confirmation" error={errors.password_confirmation}>
                            <Input id="password_confirmation" type="password" name="password_confirmation" required autoComplete="new-password" />
                        </Field>
                        <Button type="submit" variant="primary" disabled={processing}>
                            パスワードを再設定
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
