# Next.js + Go 学習リポジトリ（WSL環境）

Next.js 16.5 の実験的機能「Go Route Handlers（`route.go`）」を WSL 上で動かして学ぶためのリポジトリです。画面は従来どおり Next.js（React / TypeScript）、API は Go で書きます。学習ダッシュボードで進めた内容のメモをここに残します。

- 対象：Next.js 16.5.0（Go Route Handlers は実験的機能で、公式は本番利用を推奨していません。API や設定は今後変わる可能性があります）
- 参考：[route.go（公式ドキュメント）](https://nextjs.org/docs/app/api-reference/file-conventions/route-go)
- 姉妹リポジトリ：[nextjs-wsl](https://github.com/stangler/nextjs-wsl)（同じ Next.js を TypeScript だけで進めたもの）
- 学習の進め方：ダッシュボードのモジュール順に、1日1時間ペースを目安
- 進捗サマリ：**4 / 14 モジュール完了**（フェーズ1 進行中）

---

## セットアップ手順（モジュール1の詳細記録）

### 1. 前提条件

- WSL2 がインストール済みであること
- Ubuntu がセットアップ済みであること
- mise で Node.js と Go が管理されていること（Go は 1.24 以上が必要）
- pnpm が使えること

### 2. Node.js と Go の確認

```bash
node --version
go version
pnpm --version
```

確認時のバージョン：Node.js v26.14.0 / Go 1.27.4 / pnpm 12.5.1。

### 3. Next.js プロジェクトの作成

Go Route Handlers が入った 16.5.0 を指定して作成する。

```bash
cd ~/projects
pnpm dlx create-next-app@16.5.0 nextjs-go-wsl --yes --use-pnpm
```

推奨設定（recommended defaults）で、TypeScript、ESLint、Tailwind CSS、App Router が有効になる。Next.js 16.5.0 / React 19.3.1 が入り、`package.json` に `packageManager` も自動で入る。

### 4. Tailwind CSS の設定を足す

`create-next-app` のままだと、開発サーバーの起動時に `Unknown at rule: @theme` の警告が出る。`@tailwindcss/postcss` と PostCSS の設定が入っていないためなので、足す。

```bash
cd nextjs-go-wsl
pnpm add -D @tailwindcss/postcss@^4.3.5
```

`postcss.config.mjs`

```js
const config = {
  plugins: {
    "@tailwindcss/postcss": {},
  },
};

export default config;
```

### 5. Go Route Handlers を有効にする

`next.config.ts`

```ts
import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  experimental: { goRoutes: true },
};

export default nextConfig;
```

Turbopack（Next.js 16 の既定）と、`PATH` に通した Go 1.24 以上が必要。

### 6. 開発サーバーの起動

```bash
pnpm run dev
```

ブラウザで `http://localhost:3000` にアクセスすると、Next.js のウェルカムページが表示されます。

---

## 学習メモ

モジュールごとに「やったこと」「他フレームワークとの違い」「つまずいた点」を残します。新しいモジュールが完了したら、このセクションの末尾に追記します。

### 1. 環境構築と全体像 — 2026-12-08 ✅ 完了

**やったこと**

- WSL2（Ubuntu）上で、導入済みの mise を使って Node.js 26.14.0 と Go 1.27.4 を使用
- GitHub に `nextjs-go-wsl` を作成（`gh` コマンドが無いため、ブラウザで作成）
- `pnpm dlx create-next-app@16.5.0 nextjs-go-wsl --yes --use-pnpm` でプロジェクトを作成し、`main` を push
- `@tailwindcss/postcss` と `postcss.config.mjs` を足して、Tailwind の警告を解消
- `next.config.ts` に `experimental.goRoutes: true` を設定し、`app/api/users/route.go` で Go の API を動かした
- `pnpm run dev` で開発サーバーを起動し、`/`（200）と `/api/users`（200、JSON）を確認

**他フレームワークとの違いメモ**

- **API だけが Go で、画面は Node.js のまま**。`route.go` は `route.ts` の代わりに置く API 用のファイルで、`page.go` や `layout.go` は無い。React のレンダリングと Server Actions は、これまでどおり Node.js が担当する
- Laravel Go や Rust（フレームワーク全体が Go / Rust）と違い、Next.js + Go は、**画面と API で言語が分かれる**構成になる
- 同じ URL に、`route.go` と `page` や `route.ts` を並べることはできない
- Go のコードは、`package route`（`package main` は不可）で書き、`main` 関数は書かない。`GET`、`POST` などの関数を `route.go` に書くと、Next.js が振り分けとエントリーポイントを生成する
- `next build` では、すべての `route.go` が1つの実行ファイルにまとめられ、`next start` ではそれが1つのプロセスで動く
- 外部パッケージを使うには、`go.mod` と、事前の `go get` が必要（ビルド中に自動では取得されない）。Go は CGO 無効でビルドされる

**フレームワーク比較（API の書き方）**

| 項目 | Next.js（TypeScript） | Next.js + Go |
| --- | --- | --- |
| API のファイル | `app/api/users/route.ts` | `app/api/users/route.go` |
| 書き方 | `export function GET() { return NextResponse.json(...) }` | `func GET(w http.ResponseWriter, r *http.Request)` |
| 実行される場所 | Node.js | Go（コンパイルされた実行ファイル） |
| 必要な設定 | なし | `experimental.goRoutes: true`、Turbopack、Go 1.24 以上 |
| 画面（`page` / `layout`） | TSX | TSX（Go では書けない） |
| 開発サーバー | `pnpm run dev` | `pnpm run dev`（同じ） |
| 本番 | `pnpm run build` → `pnpm start` | 同じ（`route.go` は1つの実行ファイルにまとまる） |

**つまずいた点・注意点**

- Go Route Handlers は実験的機能で、公式は本番利用を推奨していない
- `create-next-app@16.5.0` では、`@tailwindcss/postcss` と `postcss.config.mjs` が入らず、起動時に「Unknown at rule: @theme」の警告が出る。ページは 200 で表示されるが、Tailwind のスタイルが効かなくなる。`nextjs-wsl` と同じく、足して解決した
- `pnpm-workspace.yaml` の `allowBuilds` は、`sharp` と `unrs-resolver` が最初から `false`（ビルドスクリプトを許可しない）になっている
- `gh` コマンドが入っていないので、GitHub のリポジトリはブラウザで作る必要がある
- `route.go` を `package main` にしたり、`zz_next_route_*.go`（コード生成用に予約）を作ったりしない
- `go run` や `go test` を単体で実行しても、Next.js が生成するラッパーが無いので、動作確認は `pnpm run dev` 経由で行う

#### 手を動かす課題：Go の API で User を返す

他のフレームワークの「User を1件作って取得する」課題に当たる。Go で User を作り、JSON で返す。

**1. `next.config.ts` で Go Route Handlers を有効にする**

```ts
import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  experimental: { goRoutes: true },
};

export default nextConfig;
```

**2. `app/api/users/route.go` を作る**

```go
package route

import (
	"encoding/json"
	"net/http"
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	users := []User{
		{Name: "Test User", Email: "test@example.com"},
		{Name: "Admin User", Email: "admin@example.com"},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
```

**3. 開発サーバーを起動する**

```bash
pnpm run dev
```

**4. API を呼んで確認する**

```bash
curl -s -i http://127.0.0.1:3000/api/users
```

`HTTP/1.1 200 OK`、`content-type: application/json` で、次の本文が返れば成功。

```json
[{"name":"Test User","email":"test@example.com"},{"name":"Admin User","email":"admin@example.com"}]
```

**5. 開発サーバーを止める**

`Ctrl+C` で止める。止まらないときは、`ss -ltnp` で `:3000` を握っているプロセスの PID を確認して `kill` する。

#### Next.js + Go と他フレームワークの対応表

| 項目 | Laravel Go | Next.js + Go |
| --- | --- | --- |
| Go で書く範囲 | アプリ全体 | API（`route.go`）だけ |
| 画面 | Inertia + React（`resources/js`） | Next.js の React（`app/**/page.tsx`） |
| 開発サーバー | `laravel dev` | `pnpm run dev` |
| 設定 | `go.mod` など | `experimental.goRoutes`、Go 1.24 以上 |
| 状態 | ベータ版 | 実験的機能 |

### 2. ルーティング — 2026-12-09 ✅ 完了

**やったこと**

- 他のフレームワークの「`Route::resource` で記事 CRUD の 7 ルート → `route:list` で確認」に当たる課題を、`route.go` で実装
- `app/api/articles/route.go` に `GET`（一覧）と `POST`（作成）を実装
- `app/api/articles/[id]/route.go` に `GET`（詳細）、`PUT`（更新）、`DELETE`（削除）を実装
- 記事は `id`・`title`・`body` を持つ `Article` 構造体で、データはメモリ上のスライスに持ち、`sync.Mutex` で保護
- 動的セグメント `[id]` の値は `r.PathValue("id")` で取得
- 存在しない id は `404` と `{"error":"article not found"}` を返す
- `pnpm run dev` を起動し、`curl` で 5 つのエンドポイントと 404 を確認（一覧 200、作成 201、詳細 200、更新 200、削除 200、存在しない id 404）

**他フレームワークとの違いメモ**

- **ルートの定義はファイル配置そのもの**。Laravel の `Route::resource` のようなルート定義ファイルは無く、`app/api/articles/route.go` が `/api/articles`、`app/api/articles/[id]/route.go` が `/api/articles/:id` になる
- **HTTP メソッドは関数名で決まる**。`GET`、`POST`、`PUT`、`DELETE` の名前の関数を書くと、そのメソッドのハンドラとして振り分けられる（`route.ts` の `export function GET` と同じ考え方）
- Laravel の 7 ルート（index / create / store / show / edit / update / destroy）のうち、**API になるのは 5 つだけ**。`create` と `edit` はフォームを表示する画面なので、Next.js では `page.tsx` 側で作る
- 動的セグメントの値は、Go では `r.PathValue("id")`、`route.ts` では `params` から取る
- `route:list` に当たるコマンドは無く、`curl` で叩いて確かめる
- エラーの JSON は自分で組み立てて返す。`404` などのステータスも `w.WriteHeader` で明示する

**フレームワーク比較（ルーティング）**

| 項目 | Laravel Go | Next.js + Go |
| --- | --- | --- |
| ルートの決め方 | ルート定義（resource など） | ファイル配置（`route.go`） |
| 動的な値 | ルートパラメータ | `[id]` ディレクトリ + `r.PathValue("id")` |
| メソッドの振り分け | ルート定義でメソッドを指定 | `GET` / `POST` / `PUT` / `DELETE` の関数名 |
| 作成・編集フォーム | ルートとビューが必要 | `page.tsx`（Go では書けない） |
| ルート一覧の確認 | ルート一覧コマンド | 無し（`curl` で確認） |

**つまずいた点・注意点**

- `route.go` と `[id]/route.go` は別のディレクトリ（別パッケージ）で、記事データの変数もそれぞれ別になっている（`articles` と `itemArticles`）。そのため、`POST` で作った記事は `GET /api/articles/:id` では見えず、`PUT` / `DELETE` の結果も一覧に反映されない。今回の `curl` 確認では、この共有の有無までは見ていない
- データを両方で共有するには、共通の保存先を別パッケージに切り出す必要がある。ただし、外部パッケージの扱いには `go.mod` と事前の `go get` が必要なので、学習用としては、まずメモリ上の保持のまま進めた
- `package route` と、`main` 関数を書かない決まりは、モジュール1と同じ
- 開発サーバーは、確認後に止めておく（`:3000` が残らないようにする）

#### 手を動かす課題：記事 CRUD の API を `route.go` で作る

**1. `app/api/articles/route.go` を作る**

```go
package route

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
)

type Article struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

type articleInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

var (
	articlesMu sync.Mutex
	nextID     = 3
	articles   = []Article{
		{ID: "1", Title: "First Article", Body: "Hello from Go route handler"},
		{ID: "2", Title: "Second Article", Body: "Routing module practice"},
	}
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func GET(w http.ResponseWriter, r *http.Request) {
	articlesMu.Lock()
	snapshot := make([]Article, len(articles))
	copy(snapshot, articles)
	articlesMu.Unlock()

	writeJSON(w, http.StatusOK, snapshot)
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input articleInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	articlesMu.Lock()
	id := strconv.Itoa(nextID)
	nextID++
	created := Article{ID: id, Title: input.Title, Body: input.Body}
	articles = append(articles, created)
	articlesMu.Unlock()

	writeJSON(w, http.StatusCreated, created)
}
```

**2. `app/api/articles/[id]/route.go` を作る**

```go
package route

import (
	"encoding/json"
	"net/http"
	"sync"
)

type Article struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

type articleInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

var (
	itemMu       sync.Mutex
	itemArticles = []Article{
		{ID: "1", Title: "First Article", Body: "Hello from Go route handler"},
		{ID: "2", Title: "Second Article", Body: "Routing module practice"},
	}
)

func writeItemJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func findArticleIndexLocked(id string) int {
	for i, a := range itemArticles {
		if a.ID == id {
			return i
		}
	}
	return -1
}

func GET(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	itemMu.Lock()
	idx := findArticleIndexLocked(id)
	if idx == -1 {
		itemMu.Unlock()
		writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
		return
	}
	article := itemArticles[idx]
	itemMu.Unlock()

	writeItemJSON(w, http.StatusOK, article)
}

func PUT(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var input articleInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeItemJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	itemMu.Lock()
	idx := findArticleIndexLocked(id)
	if idx == -1 {
		itemMu.Unlock()
		writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
		return
	}
	itemArticles[idx].Title = input.Title
	itemArticles[idx].Body = input.Body
	updated := itemArticles[idx]
	itemMu.Unlock()

	writeItemJSON(w, http.StatusOK, updated)
}

func DELETE(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	itemMu.Lock()
	idx := findArticleIndexLocked(id)
	if idx == -1 {
		itemMu.Unlock()
		writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
		return
	}
	itemArticles = append(itemArticles[:idx], itemArticles[idx+1:]...)
	itemMu.Unlock()

	writeItemJSON(w, http.StatusOK, map[string]string{"deleted": id})
}
```

**3. 開発サーバーを起動する**

```bash
pnpm run dev
```

**4. 5 つのエンドポイントと 404 を `curl` で確認する**

```bash
curl -s -w "\nHTTP_STATUS:%{http_code}\n" http://localhost:3000/api/articles
curl -s -w "\nHTTP_STATUS:%{http_code}\n" -X POST http://localhost:3000/api/articles -H 'Content-Type: application/json' -d '{"title":"Third Article","body":"Created via POST"}'
curl -s -w "\nHTTP_STATUS:%{http_code}\n" http://localhost:3000/api/articles/1
curl -s -w "\nHTTP_STATUS:%{http_code}\n" -X PUT http://localhost:3000/api/articles/1 -H 'Content-Type: application/json' -d '{"title":"Updated Article","body":"Updated via PUT"}'
curl -s -w "\nHTTP_STATUS:%{http_code}\n" -X DELETE http://localhost:3000/api/articles/1
curl -s -w "\nHTTP_STATUS:%{http_code}\n" http://localhost:3000/api/articles/999
```

期待する結果は、一覧 `200`、作成 `201`（`{"id":"3",...}`）、詳細 `200`、更新 `200`、削除 `200`（`{"deleted":"1"}`）、存在しない id `404`（`{"error":"article not found"}`）。

**5. 開発サーバーを止める**

`Ctrl+C` で止める。

### 3. ビュー・テンプレート — 2026-12-09 ✅ 完了

**やったこと**

- 他のフレームワークの「Blade 課題（記事一覧・記事詳細の 2 画面を共通レイアウト付きで作る）」に当たる課題を、画面は TypeScript（React）で実装。**このモジュールでは Go（`route.go`）は使っていない**
- データは DB を使わず、`lib/articles.ts` に配列で固定（記事 3 件）
- 共通レイアウトは `app/articles/layout.tsx`（ヘッダー・フッター付き）。`/articles` 以下の全ページに自動で適用される
- 部品化は `components/Card.tsx`（`title` と `children` を受け取るコンポーネント）
- 一覧は `app/articles/page.tsx`、詳細は `app/articles/[id]/page.tsx`
- 繰り返しは `map`、条件分岐は三項演算子（記事が 0 件なら「記事なし」）
- エスケープは、通常の `{article.body}` が**自動エスケープ**、`dangerouslySetInnerHTML` が**エスケープなし**。詳細ページに両方を並べて表示した
- 存在しない ID は `notFound()` で 404
- 型チェック（`pnpm exec tsc --noEmit`）とビルド（`pnpm run build`）が成功。`curl` で `/articles`（200）、`/articles/1`（200）、`/articles/99`（404）を確認

**他フレームワークとの違いメモ**

- **レイアウトの適用は、フォルダ配置で決まる**。`@extends` のような宣言は無く、`app/articles/layout.tsx` を置くだけで `/articles` 以下の全ページに自動で適用される（ネストレイアウト）。差し込み位置は `{children}`
- **テンプレートエンジンは JSX（React）**。値の出力は `{x}`、繰り返しは `map`、条件分岐は三項演算子や `&&`、部品化はコンポーネント（スロットは `children`）
- **画面は TypeScript のままで、Go では書けない**。`route.go` は API 専用で、`page` や `layout` は Go で書けない（モジュール1から変わらない）
- 自動エスケープが基本。エスケープ解除は名前が危険を示す `dangerouslySetInnerHTML` で、信頼できる HTML にだけ使う
- 動的ルートの `params` は **Promise**。`await params` してから使う。`generateStaticParams` で、プリレンダリング用のパラメータを指定する
- リンクは `<Link href="...">` に URL を直接書く（ルート名の仕組みは無い）。URL を変えるときは、リンクを全部直す
- この課題の記事データは `lib/articles.ts` で、モジュール2の Go の API（`/api/articles`）とは**つながっていない**。画面から Go の API を呼ぶ形は、後のモジュールで扱う

**フレームワーク比較（ビュー・テンプレート）**

| 項目 | Laravel Go | Next.js + Go |
| --- | --- | --- |
| テンプレートエンジン | Go 標準 `html/template`（Inertia + React と併用） | JSX（React） |
| 画面を書く言語 | Go（`resources/views/*.html`） | TypeScript（`app/**/page.tsx`） |
| 共通レイアウトの適用 | 子ビューで `{{template "layouts.app" .}}` と書く | `layout.tsx` を置くだけで自動適用 |
| 差し込み位置 | `{{block "content" .}}{{end}}` | `{children}` |
| 出力（自動エスケープ） | `{{.X}}` | `{x}` |
| エスケープ解除 | `template.HTML` 型で渡す | `dangerouslySetInnerHTML` |
| 繰り返し | `{{range}}` | `map` |
| 条件分岐 | `{{if}}` | 三項演算子 / `&&` |
| 部品化 | `components/card.html` | コンポーネント（`Card.tsx`） |
| リンク | `{{route "articles.show" "article" .ID}}` | `<Link href>`（URL を直接書く） |
| 404 | `web.Abort(http.StatusNotFound)` | `notFound()` |

**つまずいた点・注意点**

- 特になし。Tailwind の設定（`@tailwindcss/postcss` と `postcss.config.mjs`）は、モジュール1で足してあったので、スタイルは最初から効いた
- `pnpm run build` で `Experiments (use with caution): ✓ goRoutes` の警告が出る。Go Route Handlers が実験的機能であることの表示で、エラーではない
- モジュール2の `app/api/articles/` は、モジュール3の作業開始時点では**未追跡のまま**だった（README のコミットだけが先に済んでいた）。そのため、モジュール3のコミットの前に、モジュール2のコードを別コミット（`00c7d92`）に分けて入れた
- 詳細ページの `dangerouslySetInnerHTML` は、今回は固定データなので安全。ユーザー入力を出すと XSS の原因になるので、信頼できる HTML にだけ使う
- バージョン：Next.js 16.5.0 / React 19.3.1 / Tailwind CSS 4.3.3 / `@tailwindcss/postcss` ^4.3.5

#### 手を動かす課題：記事一覧・詳細を共通レイアウト付きで作る

**1. `lib/articles.ts`（記事データ）を作る**

```ts
export type Article = {
  id: number;
  title: string;
  body: string;
};

export const articles: Article[] = [
  { id: 1, title: "レイアウトの基本", body: "ネストレイアウトは <strong>layout.tsx</strong> を使う" },
  { id: 2, title: "コンポーネント", body: "<em>Card</em> と children で部品化" },
  { id: 3, title: "条件分岐と繰り返し", body: "map と三項演算子で繰り返しと分岐" },
];

export function findArticle(id: number): Article | undefined {
  return articles.find((article) => article.id === id);
}
```

**2. `components/Card.tsx`（部品）を作る**

```tsx
import type { ReactNode } from "react";

type CardProps = {
  title: string;
  children: ReactNode;
};

export default function Card({ title, children }: CardProps) {
  return (
    <div className="rounded-lg border border-gray-300 p-4">
      <h2 className="mb-2 text-xl font-bold">{title}</h2>
      <div>{children}</div>
    </div>
  );
}
```

**3. `app/articles/layout.tsx`（共通レイアウト）を作る**

```tsx
import Link from "next/link";
import type { ReactNode } from "react";

export default function ArticlesLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-screen flex-col">
      <header className="bg-black px-6 py-3">
        <Link href="/articles" className="font-bold text-white">
          Articles
        </Link>
      </header>
      <main className="mx-auto w-full max-w-2xl flex-1 px-4 py-6">{children}</main>
      <footer className="p-6 text-center text-gray-500">nextjs-go-wsl</footer>
    </div>
  );
}
```

**4. `app/articles/page.tsx`（一覧）を作る**

```tsx
import Link from "next/link";

import { articles } from "@/lib/articles";

export const metadata = {
  title: "記事一覧",
};

export default function ArticlesIndexPage() {
  return (
    <>
      <h1 className="mb-4 text-2xl font-bold">記事一覧</h1>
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
```

**5. `app/articles/[id]/page.tsx`（詳細）を作る**

```tsx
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
```

**6. 型チェックとビルドを確認する**

```bash
pnpm exec tsc --noEmit
pnpm run build
```

どちらもエラーなく終われば成功（ビルドでは `✓ goRoutes` の実験的機能の表示が出る）。

**7. 開発サーバーを起動して `curl` で確認する**

```bash
pnpm run dev
```

```bash
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:3000/articles
curl -s http://localhost:3000/articles | grep -o 'href="/articles/[0-9]*"'
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:3000/articles/1
curl -s http://localhost:3000/articles/1 | grep -o '<strong>layout.tsx</strong>\|&lt;strong&gt;layout.tsx&lt;/strong&gt;'
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:3000/articles/99
```

期待する結果は、`/articles` が `200` で記事 3 件のリンクとヘッダー・フッターがあること、`/articles/1` が `200` でエスケープなし（`<strong>` がタグのまま）とエスケープ表示（`&lt;strong&gt;`）の両方があること、`/articles/99` が `404`。

**8. 開発サーバーを止める**

`Ctrl+C` で止める。止まらないときは、`ss -ltnp` で `:3000` を握っているプロセスの PID を確認して `kill` する。

### 4. バリデーションとフォーム — 2026-12-09 ✅ 完了

**やったこと**

- 他のフレームワークの「記事作成フォームを作り、入力を検証して、エラーを表示する」課題に当たる課題を、**検証は Go（`route.go`）、画面は TypeScript の Client Component** で実装
- `app/api/articles/route.go` の `POST` に、`validateArticle` 関数を追加（全文を書き換え）
  - `title`：必須（空白だけも不可）、最大 100 文字。文字数は、バイトではなく `utf8.RuneCountInString` で数える
  - `body`：必須（空白だけも不可）
  - 失敗時は HTTP `422` と `{"errors":{"title":["..."],"body":["..."]}}`。メッセージは日本語（「タイトルは必須です」「タイトルは100文字以内で入力してください」「本文は必須です」）
  - 検証に通ったら、前後の空白を `strings.TrimSpace` で削った値を保存して `201`
- `app/articles/new/ArticleForm.tsx`（Client Component）を作成
  - 入力値は `useState` で保持。項目ごとのエラーと、ページ上部のエラー一覧を表示
  - `<form noValidate>` でブラウザの検証を止め、Go 側の検証結果だけを表示する
  - `fetch("/api/articles", { method: "POST" })` で送信。`422` なら `errors` を state に入れ、それ以外の失敗は「保存に失敗しました」、通信エラーは「通信に失敗しました」
  - 成功したら「記事を保存しました」を表示
- `app/articles/new/page.tsx`（`/articles/new`）を作成し、`app/articles/page.tsx` に「記事を作成する」リンクを追加
- 保存は、これまでどおりメモリ上のスライスへの追加のまま。`app/api/users/` と `app/api/articles/[id]/` は触っていない
- 確認：型チェックとビルド → `pnpm run dev` → `curl` で 6 ケースと `GET /articles/new`（200）→ 開発サーバーを停止
  - 空送信 `422`（title と body の両方）、101 文字 `422`、100 文字 `201`、通常の値 `201`、日本語 100 文字 `201`、日本語 101 文字 `422`
- ブラウザでは `/articles/new` の表示と、通常の入力で「記事を保存しました」が出ることを確認。空送信や 101 文字以上の `422` 表示は、`curl` の結果とフォームの実装で確認した（ブラウザでの4パターンの目視までは記録していない）

**他フレームワークとの違いメモ**

- **検証は API 側（Go）に書き、画面側には検証ルールを持たない**。画面は、`422` で返ってきた `errors` をそのまま表示するだけ。ルールを変えるときは、Go だけを直せばよい
- **フォームは Client Component（`"use client"`）が必要**。入力値の保持（`useState`）、`onSubmit`、`fetch` はブラウザ側で動くため。`page.tsx` は Server Component のまま、フォーム部分だけを別ファイルに切り出す
- **「入力値を残したまま、エラーを表示する」仕組みは自前**。Laravel の `old()` や `$errors` のような仕組みは無く、`useState` で入力値とエラーを持つ
- `422` の JSON は、Laravel の `validate()`（JSON リクエストのとき）の `errors` と近い形にした（項目名 → メッセージの配列）。ただし、この形は Next.js や Go の決まりではなく、**自分で決めた約束**
- **文字数は `utf8.RuneCountInString` で数える**。Go の `len()` はバイト数なので、日本語は 1 文字が 3 バイトになり、100 文字の日本語が 300 と数えられてしまう。`curl` で、日本語 100 文字が `201`、101 文字が `422` になることを確認した
- 検証のメッセージは、Go の側で日本語を書いて返す（言語ファイルのような仕組みは無い）
- `noValidate` を付けないと、`required` などのブラウザ標準の検証が先に動く。Go 側の検証結果を見たいので、止めている

**フレームワーク比較（バリデーションとフォーム）**

| 項目 | Laravel（参考） | Next.js + Go |
| --- | --- | --- |
| 検証を書く場所 | コントローラの `validate()` や FormRequest | `route.go` の `validateArticle`（Go） |
| 失敗時の応答 | JSON リクエストなら `422` と `errors` | `422` と `errors`（自分で組み立てる） |
| ルールの書き方 | `'title' => 'required\|max:100'` のような宣言 | `if` と `strings.TrimSpace`、`utf8.RuneCountInString` で書く |
| 文字数の数え方 | `max` は文字数 | `RuneCountInString`（`len` はバイト） |
| フォーム画面 | Blade / Inertia | TSX の Client Component（`useState` + `fetch`） |
| 入力値の保持・エラー表示 | `old()` / `$errors` | `useState` で自前 |
| ブラウザ標準の検証 | `novalidate` を付ければ止まる | `noValidate` を付ける（同じ） |

**つまずいた点・注意点**

- Go の `map` を JSON にすると、キーの並びは**名前順**になる。空送信の `422` は、`title` ではなく `body` が先に出る（`{"errors":{"body":[...],"title":[...]}}`）。画面側は項目名で引くので影響しない
- 空白だけの入力（スペースや全角スペース）も「必須です」にするため、検証の前に `strings.TrimSpace` を通している。保存する値も、空白を削ったものになる
- 不正な JSON が送られたときは、`422` ではなく `400` と `{"error":"invalid JSON body"}` を返す（モジュール2から変わらない）
- 保存はメモリ上のスライスなので、**開発サーバーを再起動すると消える**。また、画面の一覧（`lib/articles.ts`）とは**つながっていない**ため、フォームで保存した記事は `/articles` には出ない。`curl` で `GET /api/articles` を叩くと見える
- モジュール2の注意点（`articles` と `itemArticles` が別変数で共有されていない）は、今回 `[id]/route.go` を触っていないので、そのまま残っている。`POST` で作った記事は `GET /api/articles/:id` では見えない
- `ArticleForm` は、保存に成功すると「記事を保存しました」の表示に切り替わる。続けて作成するには、ページを開き直す
- `pnpm run build` で `✓ goRoutes` の実験的機能の警告が出る（エラーではない）

#### 手を動かす課題：Go で検証する記事作成フォームを作る

**1. `app/api/articles/route.go` を書き換える（全文）**

```go
package route

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

type Article struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

type articleInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type validationErrors map[string][]string

var (
	articlesMu sync.Mutex
	nextID     = 3
	articles   = []Article{
		{ID: "1", Title: "First Article", Body: "Hello from Go route handler"},
		{ID: "2", Title: "Second Article", Body: "Routing module practice"},
	}
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// validateArticle checks the input and returns messages per field.
// Length is counted in characters (runes), not bytes.
func validateArticle(input articleInput) validationErrors {
	errs := validationErrors{}

	title := strings.TrimSpace(input.Title)
	if title == "" {
		errs["title"] = append(errs["title"], "タイトルは必須です")
	} else if utf8.RuneCountInString(title) > 100 {
		errs["title"] = append(errs["title"], "タイトルは100文字以内で入力してください")
	}

	if strings.TrimSpace(input.Body) == "" {
		errs["body"] = append(errs["body"], "本文は必須です")
	}

	return errs
}

func GET(w http.ResponseWriter, r *http.Request) {
	articlesMu.Lock()
	snapshot := make([]Article, len(articles))
	copy(snapshot, articles)
	articlesMu.Unlock()

	writeJSON(w, http.StatusOK, snapshot)
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input articleInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	if errs := validateArticle(input); len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": errs})
		return
	}

	articlesMu.Lock()
	id := strconv.Itoa(nextID)
	nextID++
	created := Article{
		ID:    id,
		Title: strings.TrimSpace(input.Title),
		Body:  strings.TrimSpace(input.Body),
	}
	articles = append(articles, created)
	articlesMu.Unlock()

	writeJSON(w, http.StatusCreated, created)
}
```

**2. `app/articles/new/ArticleForm.tsx`（フォーム本体）を作る**

```tsx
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
```

**3. `app/articles/new/page.tsx`（`/articles/new`）を作る**

```tsx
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
```

**4. `app/articles/page.tsx` に「記事を作成する」リンクを足す（全文）**

```tsx
import Link from "next/link";

import { articles } from "@/lib/articles";

export const metadata = {
  title: "記事一覧",
};

export default function ArticlesIndexPage() {
  return (
    <>
      <h1 className="mb-4 text-2xl font-bold">記事一覧</h1>
      <p className="mb-4">
        <Link href="/articles/new" className="text-blue-600 underline">
          記事を作成する
        </Link>
      </p>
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
```

**5. 型チェックとビルドを確認する**

```bash
pnpm exec tsc --noEmit
pnpm run build
```

どちらもエラーなく終われば成功（ビルドでは `✓ goRoutes` の実験的機能の表示が出る）。

**6. 開発サーバーを起動して `curl` で確認する**

```bash
pnpm run dev
```

別のターミナルで、次を実行する（`bash` の例）。

```bash
# 1. 空送信 → 422
curl -s -w "\nHTTP_STATUS:%{http_code}\n" -X POST http://localhost:3000/api/articles -H 'Content-Type: application/json' -d '{"title":"","body":""}'

# 2. タイトル 101 文字 → 422
curl -s -w "\nHTTP_STATUS:%{http_code}\n" -X POST http://localhost:3000/api/articles -H 'Content-Type: application/json' -d "{\"title\":\"$(printf 'a%.0s' {1..101})\",\"body\":\"x\"}"

# 3. タイトル 100 文字 → 201
curl -s -w "\nHTTP_STATUS:%{http_code}\n" -X POST http://localhost:3000/api/articles -H 'Content-Type: application/json' -d "{\"title\":\"$(printf 'a%.0s' {1..100})\",\"body\":\"x\"}"

# 4. 通常の値 → 201
curl -s -w "\nHTTP_STATUS:%{http_code}\n" -X POST http://localhost:3000/api/articles -H 'Content-Type: application/json' -d '{"title":"テスト記事","body":"本文です"}'

# 5. 日本語 100 文字 → 201
curl -s -w "\nHTTP_STATUS:%{http_code}\n" -X POST http://localhost:3000/api/articles -H 'Content-Type: application/json' -d "{\"title\":\"$(printf 'あ%.0s' {1..100})\",\"body\":\"x\"}"

# 6. 日本語 101 文字 → 422
curl -s -w "\nHTTP_STATUS:%{http_code}\n" -X POST http://localhost:3000/api/articles -H 'Content-Type: application/json' -d "{\"title\":\"$(printf 'あ%.0s' {1..101})\",\"body\":\"x\"}"

# フォーム画面
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:3000/articles/new
```

期待する結果は、次のとおり。

- 1：`422`（`{"errors":{"body":["本文は必須です"],"title":["タイトルは必須です"]}}`）
- 2：`422`（`{"errors":{"title":["タイトルは100文字以内で入力してください"]}}`）
- 3：`201`、4：`201`、5：`201`
- 6：`422`（2 と同じメッセージ）
- `/articles/new`：`200`

**7. ブラウザで `http://localhost:3000/articles/new` を開いて確認する**

- 空のまま「保存する」→ ページ上部に「入力内容に 2 件のエラーがあります。」と、項目ごとのエラーが出る
- タイトルを 101 文字以上にして送信 → 「タイトルは100文字以内で入力してください」が出て、入力した内容は消えない
- タイトルと本文を入れて送信 → 「記事を保存しました」が出る

**8. 開発サーバーを止める**

`Ctrl+C` で止める。止まらないときは、`ss -ltnp` で `:3000` を握っているプロセスの PID を確認して `kill` する。

---

## ライセンス

この README は自由にご利用ください。
