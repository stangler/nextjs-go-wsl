"use client";

import { useState, type FormEvent } from "react";

type FieldErrors = {
  title?: string[];
  body?: string[];
};

export default function ArticleForm() {
  const [values, setValues] = useState({ title: "", body: "" });
  const [errors, setErrors] = useState<FieldErrors>({});
  const [pending, setPending] = useState(false);
  const [saved, setSaved] = useState(false);
  const [failure, setFailure] = useState("");

  const errorList = Object.values(errors).flat();

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setPending(true);
    setFailure("");

    try {
      const response = await fetch("/api/articles", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(values),
      });

      if (response.status === 422) {
        const data = (await response.json()) as { errors: FieldErrors };
        setErrors(data.errors);
        return;
      }

      if (!response.ok) {
        setFailure("保存に失敗しました");
        return;
      }

      setErrors({});
      setSaved(true);
    } catch {
      setFailure("通信に失敗しました");
    } finally {
      setPending(false);
    }
  }

  if (saved) {
    return <p>記事を保存しました</p>;
  }

  return (
    <>
      {errorList.length > 0 && (
        <div className="mb-4 rounded-lg border border-red-600 bg-red-50 p-4 text-red-700">
          <p>入力内容に {errorList.length} 件のエラーがあります。</p>
          <ul className="mt-2 list-disc pl-5">
            {errorList.map((error) => (
              <li key={error}>{error}</li>
            ))}
          </ul>
        </div>
      )}

      {failure && <p className="mb-4 text-red-700">{failure}</p>}

      {/* noValidate: ブラウザの検証を止めて、Go 側の検証結果を表示する */}
      <form onSubmit={handleSubmit} noValidate>
        <div className="mb-4">
          <label htmlFor="title" className="mb-1 block font-bold">
            タイトル
          </label>
          <input
            type="text"
            id="title"
            name="title"
            value={values.title}
            onChange={(event) => setValues({ ...values, title: event.target.value })}
            aria-invalid={errors.title ? true : undefined}
            className="w-full rounded border px-2 py-1"
          />
          {errors.title?.map((error) => (
            <p key={error} className="mt-1 text-sm text-red-700">
              {error}
            </p>
          ))}
        </div>

        <div className="mb-4">
          <label htmlFor="body" className="mb-1 block font-bold">
            本文
          </label>
          <textarea
            id="body"
            name="body"
            rows={6}
            value={values.body}
            onChange={(event) => setValues({ ...values, body: event.target.value })}
            aria-invalid={errors.body ? true : undefined}
            className="w-full rounded border px-2 py-1"
          />
          {errors.body?.map((error) => (
            <p key={error} className="mt-1 text-sm text-red-700">
              {error}
            </p>
          ))}
        </div>

        <button
          type="submit"
          disabled={pending}
          className="rounded bg-black px-4 py-2 text-white disabled:opacity-50"
        >
          {pending ? "保存中..." : "保存する"}
        </button>
      </form>
    </>
  );
}
