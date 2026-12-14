import { Form, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import GoogleButton from '@/components/GoogleButton';
import { Button, Field, Heading, Input, Text } from '@/components/ui';
import SettingsLayout from '@/layouts/SettingsLayout';
import type { SharedProps } from '@/types';

type Props = { hasPassword: boolean; googleConnected: boolean; googleLogin: boolean };

export default function Profile({ hasPassword, googleConnected, googleLogin }: Props) {
    const page = usePage<SharedProps & { errors: Record<string, string> }>();
    const user = page.props.auth.user!;
    const errors = page.props.errors;
    const [confirming, setConfirming] = useState(false);

    return (
        <SettingsLayout title="プロフィール" description="名前とメールアドレスを変更できます">
            <Form action="/settings/profile" method="patch" options={{ preserveScroll: true }} className="grid gap-6">
                {({ errors, processing }) => (
                    <>
                        <Field label="名前" htmlFor="name" error={errors.name}>
                            <Input id="name" name="name" defaultValue={user.name} required autoComplete="name" />
                        </Field>
                        <Field label="メールアドレス" htmlFor="email" error={errors.email}>
                            <Input id="email" type="email" name="email" defaultValue={user.email} required autoComplete="email" />
                        </Field>
                        {!user.email_verified_at && (
                            <Text>
                                メールアドレスが未確認です。
                                <Link href="/email/verification-notification" method="post" as="button" className="underline">
                                    確認メールを送る
                                </Link>
                            </Text>
                        )}
                        <div>
                            <Button type="submit" variant="primary" disabled={processing}>
                                保存
                            </Button>
                        </div>
                    </>
                )}
            </Form>

            {googleLogin && (
                <section className="grid gap-3 border-t border-zinc-200 pt-6 dark:border-zinc-700">
                    <Heading>Google ログイン</Heading>
                    {googleConnected ? (
                        <>
                            <Text>Google アカウントと連携しています。</Text>
                            <div>
                                <Button href="/auth/google" method="delete" size="sm">
                                    連携を解除
                                </Button>
                            </div>
                        </>
                    ) : (
                        <>
                            <Text>連携すると Google アカウントでもログインできます。</Text>
                            <div className="max-w-64">
                                <GoogleButton label="Google と連携する" />
                            </div>
                        </>
                    )}
                    {errors.google && <p className="text-sm text-red-600">{errors.google}</p>}
                </section>
            )}

            <section className="grid gap-3 border-t border-zinc-200 pt-6 dark:border-zinc-700">
                <Heading>退会</Heading>
                <Text>アカウントと、投稿した曲・セットリストなどをすべて削除します。元に戻せません。</Text>
                {confirming ? (
                    <Form action="/settings/profile" method="delete" className="grid gap-3">
                        {({ errors, processing }) => (
                            <>
                                <Field
                                    label={hasPassword ? '確認のためパスワードを入力してください' : '確認のためメールアドレスを入力してください'}
                                    htmlFor="delete-password"
                                    error={errors.password}
                                >
                                    <Input id="delete-password" name="password" type={hasPassword ? 'password' : 'email'} autoFocus />
                                </Field>
                                <div className="flex gap-2">
                                    <Button type="submit" variant="danger" disabled={processing}>
                                        退会する
                                    </Button>
                                    <Button variant="ghost" onClick={() => setConfirming(false)}>
                                        やめる
                                    </Button>
                                </div>
                            </>
                        )}
                    </Form>
                ) : (
                    <div>
                        <Button variant="danger" onClick={() => setConfirming(true)}>
                            退会する
                        </Button>
                    </div>
                )}
            </section>
        </SettingsLayout>
    );
}
