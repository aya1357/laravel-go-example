import { Form } from '@inertiajs/react';

interface Props {
    name: string;
}

export default function Dashboard({ name }: Props) {
    return (
        <main className="mx-auto flex min-h-screen max-w-sm flex-col justify-center gap-6 p-6">
            <h1 className="text-2xl font-semibold">ようこそ、{name}さん！</h1>
            <p>ここは、ログインした人だけが見られるページです。</p>

            <Form action="/logout" method="post">
                <button type="submit" className="rounded bg-gray-700 px-4 py-2 text-white">
                    ログアウト
                </button>
            </Form>
        </main>
    );
}
