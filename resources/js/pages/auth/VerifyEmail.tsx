import { Form, Link } from '@inertiajs/react';

import { Button } from '@/components/ui';
import AuthLayout from '@/layouts/AuthLayout';

export default function VerifyEmail({ email }: { email: string }) {
    return (
        <AuthLayout title="メールアドレスの確認" description={`${email} に届いたリンクを開いて、メールアドレスを確認してください。`}>
            <Form action="/email/verification-notification" method="post">
                {({ processing }) => (
                    <Button type="submit" variant="primary" disabled={processing} className="w-full">
                        確認メールを送り直す
                    </Button>
                )}
            </Form>
            <Link href="/logout" method="post" as="button" className="text-sm text-zinc-500 underline">
                ログアウト
            </Link>
        </AuthLayout>
    );
}
