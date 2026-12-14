import { Form } from '@inertiajs/react';

import { Button, Field, Input, TextLink } from '@/components/ui';
import AuthLayout from '@/layouts/AuthLayout';

export default function ForgotPassword() {
    return (
        <AuthLayout title="パスワードの再設定" description="登録したメールアドレスに再設定用のリンクを送ります">
            <Form action="/forgot-password" method="post" className="flex flex-col gap-6">
                {({ errors, processing }) => (
                    <>
                        <Field label="メールアドレス" htmlFor="email" error={errors.email}>
                            <Input id="email" type="email" name="email" required autoFocus placeholder="email@example.com" />
                        </Field>
                        <Button type="submit" variant="primary" disabled={processing}>
                            リンクを送る
                        </Button>
                    </>
                )}
            </Form>
            <p className="text-center text-sm text-zinc-500">
                <TextLink href="/login">ログインに戻る</TextLink>
            </p>
        </AuthLayout>
    );
}
