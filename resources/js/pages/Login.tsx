import { Form, Link } from '@inertiajs/react';

export default function Login() {
    return (
        <main className="mx-auto flex min-h-screen max-w-sm flex-col justify-center gap-6 p-6">
            <h1 className="text-2xl font-semibold">ログイン</h1>

            <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <label className="flex flex-col gap-1">
                            メールアドレス
                            <input
                                type="email"
                                name="email"
                                autoComplete="email"
                                className="rounded border border-gray-300 px-3 py-2"
                            />
                            {errors.email && <span className="text-sm text-red-600">{errors.email}</span>}
                        </label>

                        <label className="flex flex-col gap-1">
                            パスワード
                            <input
                                type="password"
                                name="password"
                                autoComplete="current-password"
                                className="rounded border border-gray-300 px-3 py-2"
                            />
                            {errors.password && <span className="text-sm text-red-600">{errors.password}</span>}
                        </label>

                        <label className="flex items-center gap-2">
                            <input type="checkbox" name="remember" value="true" />
                            ログインしたままにする
                        </label>

                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded bg-blue-600 px-4 py-2 text-white disabled:opacity-50"
                        >
                            ログイン
                        </button>
                    </>
                )}
            </Form>

            <Link href="/register" className="text-blue-600 underline">
                はじめての人はこちら（会員登録）
            </Link>
        </main>
    );
}
