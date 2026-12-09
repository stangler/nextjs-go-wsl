import Link from "next/link";
import { notFound } from "next/navigation";
import { connection } from "next/server";
import { Suspense } from "react";

import Card from "@/components/Card";
import { fetchArticle } from "@/lib/articles";

interface ArticlesShowPageProps {
  params: Promise<{
    id: string;
  }>;
}

async function ArticleDetail({ params }: ArticlesShowPageProps) {
  await connection();
  const { id } = await params;
  const numericId = Number(id);

  if (!/^\d+$/.test(id) || !Number.isSafeInteger(numericId) || numericId <= 0) {
    notFound();
  }

  const article = await fetchArticle(numericId);
  if (!article) {
    notFound();
  }

  return (
    <>
      <Card title={article.title}>
        <p>{article.body}</p>
      </Card>
      <p className="mt-4 flex gap-4">
        <Link href="/articles" className="text-blue-600 underline">
          一覧へ戻る
        </Link>
        <Link href={`/articles/${article.id}/edit`} className="text-blue-600 underline">
          編集する
        </Link>
      </p>
    </>
  );
}

export default function ArticlesShowPage(props: ArticlesShowPageProps) {
  return (
    <Suspense fallback={<p>読み込み中...</p>}>
      <ArticleDetail params={props.params} />
    </Suspense>
  );
}
