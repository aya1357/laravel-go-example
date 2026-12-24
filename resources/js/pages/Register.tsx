import { Form, Link } from '@inertiajs/react';

export default function Register() {
    return (
        <main className="mx-auto flex min-h-screen max-w-sm flex-col justify-center gap-6 p-6">
            <h1 className="text-2xl font-semibold">会員登録</h1>

            <Form
                action="/register"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="flex flex-col gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <label className="flex flex-col gap-1">
                            名前
                            <input
                                type="text"
                                name="name"
                                autoComplete="name"
                                className="rounded border border-gray-300 px-3 py-2"
                            />
                            {errors.name && <span className="text-sm text-red-600">{errors.name}</span>}
                        </label>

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
                            パスワード（8文字以上）
                            <input
                                type="password"
                                name="password"
                                autoComplete="new-password"
                                className="rounded border border-gray-300 px-3 py-2"
                            />
                            {errors.password && <span className="text-sm text-red-600">{errors.password}</span>}
                        </label>

                        <label className="flex flex-col gap-1">
                            パスワード（もう一度）
                            <input
                                type="password"
                                name="password_confirmation"
                                autoComplete="new-password"
                                className="rounded border border-gray-300 px-3 py-2"
                            />
                        </label>

                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded bg-blue-600 px-4 py-2 text-white disabled:opacity-50"
                        >
                            登録する
                        </button>
                    </>
                )}
            </Form>

            <Link href="/login" className="text-blue-600 underline">
                もう登録した人はこちら（ログイン）
            </Link>
        </main>
    );
}
