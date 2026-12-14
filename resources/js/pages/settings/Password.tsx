import { Form } from '@inertiajs/react';

import { Button, Field, Input } from '@/components/ui';
import SettingsLayout from '@/layouts/SettingsLayout';

export default function Password({ hasPassword }: { hasPassword: boolean }) {
    return (
        <SettingsLayout
            title="パスワード"
            description={hasPassword ? '安全のため長くて推測されにくいパスワードにしてください' : 'パスワードを設定すると、メールアドレスでもログインできます'}
        >
            <Form
                action="/settings/password"
                method="put"
                resetOnError
                resetOnSuccess
                options={{ preserveScroll: true }}
                className="grid gap-6"
            >
                {({ errors, processing }) => (
                    <>
                        {hasPassword && (
                            <Field label="今のパスワード" htmlFor="current_password" error={errors.current_password}>
                                <Input id="current_password" type="password" name="current_password" autoComplete="current-password" />
                            </Field>
                        )}
                        <Field label="新しいパスワード" htmlFor="password" error={errors.password} description="8文字以上">
                            <Input id="password" type="password" name="password" autoComplete="new-password" />
                        </Field>
                        <Field label="新しいパスワード（確認）" htmlFor="password_confirmation" error={errors.password_confirmation}>
                            <Input id="password_confirmation" type="password" name="password_confirmation" autoComplete="new-password" />
                        </Field>
                        <div>
                            <Button type="submit" variant="primary" disabled={processing}>
                                保存
                            </Button>
                        </div>
                    </>
                )}
            </Form>
        </SettingsLayout>
    );
}
