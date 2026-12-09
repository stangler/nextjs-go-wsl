import Link from "next/link";

import ArticleForm from "./ArticleForm";

export const metadata = {
  title: "記事作成",
};

export default function ArticlesNewPage() {
  return (
    <>
      <h1 className="mb-4 text-2xl font-bold">記事作成</h1>
      <ArticleForm />
      <p className="mt-4">
        <Link href="/articles" className="text-blue-600 underline">
          一覧へ戻る
        </Link>
      </p>
    </>
  );
}
