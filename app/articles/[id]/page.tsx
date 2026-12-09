import Link from "next/link";
import { notFound } from "next/navigation";

import Card from "@/components/Card";
import { articles, findArticle } from "@/lib/articles";

export async function generateStaticParams() {
  return articles.map((article) => ({ id: String(article.id) }));
}

interface ArticlesShowPageProps {
  params: Promise<{
    id: string;
  }>;
}

export default async function ArticlesShowPage({ params }: ArticlesShowPageProps) {
  const { id } = await params;
  const article = findArticle(Number(id));

  if (!article) {
    notFound();
  }

  return (
    <>
      <Card title={article.title}>
        <p dangerouslySetInnerHTML={{ __html: article.body }} />
        <p>エスケープ表示: {article.body}</p>
      </Card>
      <p className="mt-4">
        <Link href="/articles" className="text-blue-600 underline">
          一覧へ戻る
        </Link>
      </p>
    </>
  );
}
