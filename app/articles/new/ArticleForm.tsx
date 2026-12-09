"use client";
import { useState, type FormEvent } from "react";
type FieldErrors = { title?: string[]; body?: string[]; published_at?: string[] };
function toIsoOrNull(v: string): string | null { const t = v.trim(); if (!t) return null; const d = new Date(t); return Number.isNaN(d.getTime()) ? t : d.toISOString(); }
export default function ArticleForm() {
  const [values, setValues] = useState({ title: "", body: "", publishedAt: "" });
  const [errors, setErrors] = useState<FieldErrors>({});
  const [pending, setPending] = useState(false);
  const [saved, setSaved] = useState(false);
  const [failure, setFailure] = useState("");
  const errorList = Object.values(errors).flat();
  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault(); setPending(true); setFailure("");
    try {
      const r = await fetch("/api/articles", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ title: values.title, body: values.body, published_at: toIsoOrNull(values.publishedAt) }) });
      if (r.status === 422) { const d = (await r.json()) as { errors: FieldErrors }; setErrors(d.errors); return; }
      if (!r.ok) { setFailure("保存に失敗しました"); return; }
      setErrors({}); setSaved(true);
    } catch { setFailure("通信に失敗しました"); } finally { setPending(false); }
  }
  if (saved) return <p>記事を保存しました</p>;
  return (<>
    {errorList.length > 0 && (<div className="mb-4 rounded-lg border border-red-600 bg-red-50 p-4 text-red-700"><p>入力内容に {errorList.length} 件のエラーがあります。</p><ul className="mt-2 list-disc pl-5">{errorList.map((err) => (<li key={err}>{err}</li>))}</ul></div>)}
    {failure && <p className="mb-4 text-red-700">{failure}</p>}
    <form onSubmit={handleSubmit} noValidate>
      <div className="mb-4"><label htmlFor="title" className="mb-1 block font-bold">タイトル</label><input type="text" id="title" name="title" value={values.title} onChange={(e) => setValues({ ...values, title: e.target.value })} aria-invalid={errors.title ? true : undefined} className="w-full rounded border px-2 py-1" />{errors.title?.map((err) => (<p key={err} className="mt-1 text-sm text-red-700">{err}</p>))}</div>
      <div className="mb-4"><label htmlFor="body" className="mb-1 block font-bold">本文</label><textarea id="body" name="body" rows={6} value={values.body} onChange={(e) => setValues({ ...values, body: e.target.value })} aria-invalid={errors.body ? true : undefined} className="w-full rounded border px-2 py-1" />{errors.body?.map((err) => (<p key={err} className="mt-1 text-sm text-red-700">{err}</p>))}</div>
      <div className="mb-4"><label htmlFor="published_at" className="mb-1 block font-bold">公開日時</label><input type="datetime-local" id="published_at" name="published_at" value={values.publishedAt} onChange={(e) => setValues({ ...values, publishedAt: e.target.value })} aria-invalid={errors.published_at ? true : undefined} className="rounded border px-2 py-1" />{errors.published_at?.map((err) => (<p key={err} className="mt-1 text-sm text-red-700">{err}</p>))}</div>
      <button type="submit" disabled={pending} className="rounded bg-black px-4 py-2 text-white disabled:opacity-50">{pending ? "保存中..." : "保存する"}</button>
    </form>
  </>);
}
