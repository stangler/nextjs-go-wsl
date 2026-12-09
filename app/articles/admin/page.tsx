import Link from "next/link";
import { connection } from "next/server";
import { Suspense } from "react";
import { fetchArticles, type Article } from "@/lib/articles";
export const metadata = { title: "記事管理一覧" };
function getStatus(pub: string | null, nowMs: number) {
  if (!pub) return { label: "未公開", cls: "bg-gray-200 text-gray-800" };
  const ms = Date.parse(pub);
  if (Number.isNaN(ms) || ms > nowMs) return { label: "公開予定", cls: "bg-amber-100 text-amber-900" };
  return { label: "公開中", cls: "bg-emerald-100 text-emerald-900" };
}
function fmtDate(pub: string | null): string {
  if (!pub) return "-";
  const d = new Date(pub);
  return Number.isNaN(d.getTime()) ? pub : d.toLocaleString("ja-JP");
}
async function loadAdminData() {
  await connection();
  const list: Article[] = await fetchArticles({ all: true });
  return { list, nowMs: Date.now() };
}
async function AdminTable() {
  const { list, nowMs } = await loadAdminData();
  if (list.length === 0) return <p>記事なし</p>;
  return (<table className="w-full border-collapse border border-gray-300 text-left text-sm"><thead><tr className="bg-gray-100"><th className="border border-gray-300 px-3 py-2">ID</th><th className="border border-gray-300 px-3 py-2">タイトル</th><th className="border border-gray-300 px-3 py-2">状態</th><th className="border border-gray-300 px-3 py-2">公開日時</th><th className="border border-gray-300 px-3 py-2">操作</th></tr></thead><tbody>{list.map((a) => { const st = getStatus(a.published_at, nowMs); return (<tr key={a.id}><td className="border border-gray-300 px-3 py-2">{a.id}</td><td className="border border-gray-300 px-3 py-2">{a.title}</td><td className="border border-gray-300 px-3 py-2"><span className={`inline-block rounded px-2 py-0.5 text-xs font-semibold ${st.cls}`}>{st.label}</span></td><td className="border border-gray-300 px-3 py-2">{fmtDate(a.published_at)}</td><td className="border border-gray-300 px-3 py-2"><Link href={`/articles/${a.id}/edit`} className="text-blue-600 underline">編集</Link></td></tr>); })}</tbody></table>);
}
export default function ArticlesAdminPage() {
  return (<><h1 className="mb-4 text-2xl font-bold">記事管理一覧</h1><div className="mb-4 flex gap-4"><Link href="/articles" className="text-blue-600 underline">公開一覧へ戻る</Link><Link href="/articles/new" className="text-blue-600 underline">記事を作成する</Link></div><Suspense fallback={<p>読み込み中...</p>}><AdminTable /></Suspense></>);
}
