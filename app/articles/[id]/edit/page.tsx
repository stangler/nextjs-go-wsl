import Link from "next/link";
import { notFound } from "next/navigation";
import { connection } from "next/server";
import { Suspense } from "react";
import { fetchArticle } from "@/lib/articles";
import EditForm from "./EditForm";
export const metadata = { title: "記事編集" };
async function EditContent({ params }: { params: Promise<{ id: string }> }) {
  await connection();
  const { id } = await params;
  const n = Number(id);
  if (!/^\d+$/.test(id) || !Number.isSafeInteger(n) || n <= 0) notFound();
  const article = await fetchArticle(n, { all: true });
  if (!article) notFound();
  return (<><h1 className="mb-4 text-2xl font-bold">記事編集（#{article.id}）</h1><EditForm article={article} /><p className="mt-4 flex gap-4"><Link href="/articles/admin" className="text-blue-600 underline">管理一覧へ戻る</Link><Link href="/articles" className="text-blue-600 underline">公開一覧へ戻る</Link></p></>);
}
export default function ArticlesEditPage(props: { params: Promise<{ id: string }> }) {
  return (<Suspense fallback={<p>読み込み中...</p>}><EditContent params={props.params} /></Suspense>);
}
