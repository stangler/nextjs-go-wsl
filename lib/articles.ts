export type Article = {
  id: number;
  title: string;
  body: string;
  published_at: string | null;
  created_at: number;
  updated_at: number;
};

function getBaseUrl(): string {
  const configured = process.env.API_BASE_URL?.trim();
  if (configured) {
    return configured.replace(/\/+$/, "");
  }
  return "http://localhost:3000";
}

export async function fetchArticles(options?: { all?: boolean }): Promise<Article[]> {
  const query = options?.all ? "?all=1" : "";
  const url = `${getBaseUrl()}/api/articles${query}`;
  const res = await fetch(url, { cache: "no-store" });
  if (!res.ok) {
    throw new Error(`Failed to fetch articles: ${res.status}`);
  }
  const data = (await res.json()) as Article[] | null;
  return Array.isArray(data) ? data : [];
}

export async function fetchArticle(id: number, options?: { all?: boolean }): Promise<Article | null> {
  if (!Number.isInteger(id) || id <= 0) {
    return null;
  }
  const query = options?.all ? "?all=1" : "";
  const url = `${getBaseUrl()}/api/articles/${id}${query}`;
  const res = await fetch(url, { cache: "no-store" });
  if (res.status === 404) {
    return null;
  }
  if (!res.ok) {
    throw new Error(`Failed to fetch article ${id}: ${res.status}`);
  }
  return (await res.json()) as Article;
}
