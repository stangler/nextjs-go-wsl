import Link from "next/link";
import { connection } from "next/server";
import { Suspense } from "react";

import { fetchArticles } from "@/lib/articles";

export const metadata = {
  title: "記事一覧",
};

async function PublishedArticlesList() {
  await connection();
  const articles = await fetchArticles();
  const longBodyCount = articles.filter(
    (article) => [...article.body].length >= 30
  ).length;

  return (
    <>
      <p className="mb-4 text-sm text-gray-700">本文30文字以上の記事：{longBodyCount}件</p>
      {articles.length === 0 ? (
        <p>記事なし</p>
      ) : (
        <ul className="list-disc pl-6">
          {articles.map((article) => (
            <li key={article.id}>
              <Link href={`/articles/${article.id}`} className="text-blue-600 underline">
                {article.title}
              </Link>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}

export default function ArticlesIndexPage() {
  return (
    <>
      <h1 className="mb-4 text-2xl font-bold">記事一覧</h1>
      <div className="mb-4 flex gap-4">
        <Link href="/articles/new" className="text-blue-600 underline">
          記事を作成する
        </Link>
        <Link href="/articles/admin" className="text-blue-600 underline">
          管理一覧
        </Link>
      </div>
      <Suspense fallback={<p>読み込み中...</p>}>
        <PublishedArticlesList />
      </Suspense>
    </>
  );
}
