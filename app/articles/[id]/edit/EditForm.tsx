"use client";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import type { Article } from "@/lib/articles";
type FieldErrors = { title?: string[]; body?: string[]; published_at?: string[] };
function toLocalInput(iso: string | null): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const p = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}`;
}
function toIsoOrNull(v: string): string | null {
  const t = v.trim();
  if (!t) return null;
  const d = new Date(t);
  return Number.isNaN(d.getTime()) ? t : d.toISOString();
}
export default function EditForm({ article }: { article: Article }) {
  const router = useRouter();
  const [values, setValues] = useState({ title: article.title, body: article.body, publishedAt: toLocalInput(article.published_at) });
  const [errors, setErrors] = useState<FieldErrors>({});
  const [pending, setPending] = useState(false);
  const [savedMsg, setSavedMsg] = useState("");
  const [failure, setFailure] = useState("");
  const errorList = Object.values(errors).flat();
  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault(); setPending(true); setFailure(""); setSavedMsg("");
    try {
      const r = await fetch(`/api/articles/${article.id}`, { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ title: values.title, body: values.body, published_at: toIsoOrNull(values.publishedAt) }) });
      if (r.status === 422) { const d = (await r.json()) as { errors: FieldErrors }; setErrors(d.errors); return; }
      if (!r.ok) { setFailure("更新に失敗しました"); return; }
      const updated = (await r.json()) as Article;
      setValues({ title: updated.title, body: updated.body, publishedAt: toLocalInput(updated.published_at) });
      setErrors({}); setSavedMsg("記事を更新しました"); router.refresh();
    } catch { setFailure("通信に失敗しました"); } finally { setPending(false); }
  }
  async function handleDelete() {
    setPending(true); setFailure("");
    try {
      const r = await fetch(`/api/articles/${article.id}`, { method: "DELETE" });
      if (!r.ok) { setFailure("削除に失敗しました"); setPending(false); return; }
      router.push("/articles/admin"); router.refresh();
    } catch { setFailure("通信に失敗しました"); setPending(false); }
  }
  return (<>
    {savedMsg && <p className="mb-4 rounded border border-emerald-600 bg-emerald-50 p-3 text-emerald-900">{savedMsg}</p>}
    {errorList.length > 0 && (<div className="mb-4 rounded-lg border border-red-600 bg-red-50 p-4 text-red-700"><p>入力内容に {errorList.length} 件のエラーがあります。</p><ul className="mt-2 list-disc pl-5">{errorList.map((err) => (<li key={err}>{err}</li>))}</ul></div>)}
    {failure && <p className="mb-4 text-red-700">{failure}</p>}
    <form onSubmit={handleSubmit} noValidate>
      <div className="mb-4"><label htmlFor="title" className="mb-1 block font-bold">タイトル</label><input type="text" id="title" name="title" value={values.title} onChange={(e) => setValues({ ...values, title: e.target.value })} aria-invalid={errors.title ? true : undefined} className="w-full rounded border px-2 py-1" />{errors.title?.map((err) => (<p key={err} className="mt-1 text-sm text-red-700">{err}</p>))}</div>
      <div className="mb-4"><label htmlFor="body" className="mb-1 block font-bold">本文</label><textarea id="body" name="body" rows={6} value={values.body} onChange={(e) => setValues({ ...values, body: e.target.value })} aria-invalid={errors.body ? true : undefined} className="w-full rounded border px-2 py-1" />{errors.body?.map((err) => (<p key={err} className="mt-1 text-sm text-red-700">{err}</p>))}</div>
      <div className="mb-4"><label htmlFor="published_at" className="mb-1 block font-bold">公開日時</label><input type="datetime-local" id="published_at" name="published_at" value={values.publishedAt} onChange={(e) => setValues({ ...values, publishedAt: e.target.value })} aria-invalid={errors.published_at ? true : undefined} className="rounded border px-2 py-1" />{errors.published_at?.map((err) => (<p key={err} className="mt-1 text-sm text-red-700">{err}</p>))}</div>
      <div className="flex items-center gap-4"><button type="submit" disabled={pending} className="rounded bg-black px-4 py-2 text-white disabled:opacity-50">{pending ? "処理中..." : "更新する"}</button><button type="button" onClick={handleDelete} disabled={pending} className="rounded border border-red-700 px-4 py-2 text-red-700 disabled:opacity-50">削除する</button></div>
    </form>
  </>);
}
