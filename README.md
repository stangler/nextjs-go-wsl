# Next.js + Go 学習リポジトリ（WSL環境）

Next.js 16.5 の実験的機能「Go Route Handlers（`route.go`）」を WSL 上で動かして学ぶためのリポジトリです。画面は従来どおり Next.js（React / TypeScript）、API は Go で書きます。学習ダッシュボードで進めた内容のメモをここに残します。

- 対象：Next.js 16.5.0（Go Route Handlers は実験的機能で、公式は本番利用を推奨していません。API や設定は今後変わる可能性があります）
- 参考：[route.go（公式ドキュメント）](https://nextjs.org/docs/app/api-reference/file-conventions/route-go)
- 姉妹リポジトリ：[nextjs-wsl](https://github.com/stangler/nextjs-wsl)（同じ Next.js を TypeScript だけで進めたもの）
- 学習の進め方：ダッシュボードのモジュール順に、1日1時間ペースを目安
- 進捗サマリ：**5 / 14 モジュール完了**（フェーズ1 進行中）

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

### 5. モデルと公開スコープ — 2026-12-10 ✅ 完了

**やったこと**

- 他のフレームワークの「Eloquent 基礎（Article モデルを DB に保存し、公開済みだけを取り出すスコープを書く）」課題に当たる課題を、**保存と検索は Go、画面は TypeScript** で実装
- 記事を **SQLite**（`modernc.org/sqlite`、cgo 不要）に保存。保存先は `data/app.db`（環境変数 `ARTICLES_DB_PATH` で変更可。`.gitignore` に `data/` を追加）
- 共通の保存処理を `internal/articlestore/` パッケージに切り出し、`app/api/articles/route.go` と `app/api/articles/[id]/route.go` の**両方がここを使う**（モジュール2・4の「記事データが別変数で共有されない」を解消）
- テーブル `articles`：`id`（自動採番）、`title`、`body`、`published_at`（NULL 可）、`created_at`、`updated_at`。日時は UTC の Unix 秒で保存
- **公開スコープ**：`published_at IS NOT NULL AND published_at <= now`。`now` は引数で渡し、現在時刻ちょうどは含み、1秒後は含まない。公開済みの一覧は `published_at` の新しい順
- **マスアサインメント対策**：受け取るのは `Input` 構造体（`title` / `body` / `published_at`）だけ。JSON に `id` や `created_at` が混ざっても、エラーにせず無視する（`DisallowUnknownFields` は使わない）。`id` は自動採番、`created_at` / `updated_at` はサーバー側で設定
- `published_at` の扱い：作成で省略または `null` なら未公開。更新で省略なら現在値を保持、`null` なら未公開に戻す、日時文字列（RFC3339）ならその値。形式が不正なら `422` と `{"errors":{"published_at":["公開日時の形式が正しくありません"]}}`
- API：`GET /api/articles`（公開済みのみ。`?all=1` で全件、`id` の降順）、`GET /api/articles/:id`（公開済みのみ。`?all=1` で状態を問わず）、`POST`（作成）、`PUT`（更新）、`DELETE`（削除）。存在しない id は `404`。モジュール4の検証（`title`・`body`）は POST と PUT の両方に適用
- 画面を Go の API につないだ（`lib/articles.ts` はハードコードの配列から `fetch` に変更）
  - `/articles`：公開済み一覧。`filter` で「本文30文字以上の記事」の件数を表示
  - `/articles/[id]`：詳細。公開前や存在しない id は 404。本文は通常出力（自動エスケープ）に変更
  - `/articles/admin`（新規）：全件の管理一覧。公開状態のバッジ（公開中 / 公開予定 / 未公開）と編集リンク
  - `/articles/new`：公開日時の入力欄を追加
  - `/articles/[id]/edit`（新規）：更新と削除
- テスト（`internal/articlestore/store_test.go`）：3つのテスト関数で、CRUD と日時、公開スコープと並び順、マスアサインメントと `published_at` の遷移を確認。`go test ./...`、`gofmt`、`go vet`、`pnpm run lint`、`pnpm run build` が成功
- 確認：`curl`（下記）→ ブラウザで「作成 → 公開表示 → 管理一覧のバッジ → 編集 → 更新 → 削除」→ 開発サーバーを停止し、確認用の記事を削除

**他フレームワークとの違いメモ**

- **ORM は無く、SQL を自分で書く**。`database/sql` に SQL 文を渡し、結果を `Scan` で構造体に詰める。Laravel の `Article::where(...)` のような書き方は無い
- **スコープは関数で作る**。Laravel の `scopePublished` に当たるものは、`WHERE published_at IS NOT NULL AND published_at <= ?` を持つメソッド（`List` / `Find` の `onlyPublished`）。`now` を引数にすると、テストで時刻を固定できる
- **マスアサインメント対策は、入力用の構造体を分けるだけ**。`$fillable` のような宣言は無く、`Input` に載せたフィールドしか読まない。Go の `json.Decoder` は、構造体に無いキーを黙って捨てる
- **`created_at` / `updated_at` は自動ではない**。`Create` と `Update` の中で自分で設定する。設定し忘れると、画面から作った記事だけ日時が欠ける
- **共通コードは `internal/` に置く**。`route.go` のパッケージ（`package route`）はディレクトリごとに別なので、変数を共有するには、別パッケージ（`nextjs-go-wsl/internal/articlestore`）に切り出して import する。import のためには `go.mod` のモジュール名（`nextjs-go-wsl`）が使われる
- **画面から API を呼ぶには、ベース URL が要る**。Server Component の `fetch` は絶対 URL が必要なので、`API_BASE_URL`（未設定なら `http://localhost:3000`）を使う
- **リクエストごとに取得するページは、`connection()` と `Suspense` で動的にする**。ビルド時にデータを取りに行かせないため。`generateStaticParams` は外した
- **ブラウザの `datetime-local` の値には、タイムゾーンが無い**。送る前に `toISOString()` で変換し、空なら `null` を送る（未公開に戻せる）。編集画面の初期値は、ブラウザのローカル時刻の `YYYY-MM-DDTHH:mm` に変換して欄に入れる

**フレームワーク比較（モデルと公開スコープ）**

| 項目 | Laravel Go | Next.js + Go |
| --- | --- | --- |
| モデル | 素の構造体（`models.Article`）+ マイグレーション | 素の構造体（`articlestore.Article`）+ `CREATE TABLE IF NOT EXISTS` |
| 保存の書き方 | `db.Table("articles").InsertGetID(...)` | `database/sql` の `Exec` に SQL を渡す |
| DB | SQLite（`bootstrap/app.go` にドライバを足す） | SQLite（`modernc.org/sqlite` を `go get`） |
| 公開済みスコープ | `models.Published(now)` | `List` / `Find` の `onlyPublished`（`now` は引数） |
| 許可する属性 | 入力構造体 + 値を自分で組み立てる | 入力構造体 `Input`（それ以外のキーは無視） |
| 更新で `published_at` が省略されたとき | `validation.Sometimes[T]` で保持 | `json.RawMessage` で「省略」と `null` を区別し、省略なら保持 |
| `created_at` / `updated_at` | 自動ではない（`Store` / `Update` で設定） | 自動ではない（`Create` / `Update` で設定） |
| 画面 | Inertia + React | Next.js の React（API を `fetch`） |
| テスト | `go test ./...` | `go test ./...`（`internal/articlestore` だけ。`route.go` は単体では動かない） |

**つまずいた点・注意点**

- WSL の端末に複数行をまとめて貼り付けると、`cat <<'EOF'` が途中で途切れた。`printf '%s\n'` による1行コマンドに切り替えて対処した
- `app/articles/admin/page.tsx` で ESLint のエラー（`react-hooks/purity`）が出た。レンダー中の `Date.now()` が原因なので、データ取得の関数（`loadAdminData()`）の中へ移して解消した
- `pnpm run dev` を止めても、`next-server` の子プロセスがポート 3000 を握ったままだった。`ss -ltnp` で子の PID を確認して `kill` し、解放を確認した
- 画面の `lib/articles.ts` と Go の API がつながったので、モジュール3〜4の注意点（フォームで保存した記事が `/articles` に出ない、`POST` した記事が `GET /api/articles/:id` で見えない）は、解消した。記事は DB にあり、開発サーバーを再起動しても消えない
- `created_at` / `updated_at` は、JSON では RFC3339 ではなく **Unix 秒の整数**で返る。`published_at` は RFC3339 の文字列または `null`
- `Update` は、同じ秒に2回更新されても `updated_at` が進むよう、現在値以下なら現在値 + 1 にしている
- `PUT` の検証は、`route.go`（`validateInput`）と `[id]/route.go`（`validateUpdateInput`）に、それぞれ書いてある（`package route` が別のため、そのまま共有できない）。ルールを変えるときは両方を直す
- `go.mod` では、`modernc.org/sqlite` が `// indirect` の表記になっている。ビルドとテストは通っている
- 公開前の記事は、`/articles/[id]` では 404。編集と管理一覧は、`?all=1` で取得する
- `ArticleForm` は、保存に成功すると「記事を保存しました」の表示に切り替わる（モジュール4と同じ）。続けて作成するには、ページを開き直す
- `app/articles/new/ArticleForm.tsx`・`app/articles/[id]/edit/EditForm.tsx`・`app/articles/admin/page.tsx` は、コミットされたコードが1行に詰めた書き方になっている。動作は同じ
- `curl` の確認では、不正な `published_at` と空送信の `422`、作成・一覧・`?all=1`・更新（`published_at: null` で未公開に戻す）・削除を確認した。タイトル 101 文字、存在しない id の `404`、`id` を混ぜた POST が成功するケースは、`curl` では記録していない（マスアサインメントはユニットテストで確認）
- `pnpm run build` で `✓ goRoutes` の実験的機能の警告が出る（エラーではない）

#### 手を動かす課題：記事を SQLite に保存し、公開スコープを作る

**1. SQLite のドライバを取得し、`.gitignore` に `data/` を足す**

```bash
go get modernc.org/sqlite
```

`.gitignore` の末尾に追加する。

```
# sqlite database
data/
```

**2. `internal/articlestore/store.go` を作る**

```go
package articlestore

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

var (
	ErrNotFound         = errors.New("article not found")
	ErrInvalidPublished = errors.New("invalid published_at")
)

type Article struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   int64      `json:"created_at"`
	UpdatedAt   int64      `json:"updated_at"`
}

type Input struct {
	Title       string          `json:"title"`
	Body        string          `json:"body"`
	PublishedAt json.RawMessage `json:"published_at"`
}

type Store struct {
	db *sql.DB
}

var (
	defaultOnce  sync.Once
	defaultStore *Store
	defaultErr   error
)

func Default() (*Store, error) {
	defaultOnce.Do(func() {
		dbPath := os.Getenv("ARTICLES_DB_PATH")
		if strings.TrimSpace(dbPath) == "" {
			dbPath = filepath.Join("data", "app.db")
		}
		defaultStore, defaultErr = Open(dbPath)
	})
	return defaultStore, defaultErr
}

func Open(path string) (*Store, error) {
	if path != ":memory:" && !strings.HasPrefix(path, "file:") {
		dir := filepath.Dir(path)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create db directory: %w", err)
			}
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	const schema = `
CREATE TABLE IF NOT EXISTS articles (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	body TEXT NOT NULL,
	published_at INTEGER,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
);`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create articles table: %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func ParsePublishedAtForCreate(raw json.RawMessage) (*time.Time, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil, nil
	}
	var str string
	if err := json.Unmarshal(raw, &str); err != nil {
		return nil, ErrInvalidPublished
	}
	t, err := parseRFC3339(str)
	if err != nil {
		return nil, ErrInvalidPublished
	}
	return &t, nil
}

// ParsePublishedAtForUpdate returns:
// - changed=false: published_at omitted in JSON -> keep existing value
// - changed=true, val=nil: published_at explicitly null -> unpublish
// - changed=true, val!=nil: published_at set to parsed RFC3339 time
func ParsePublishedAtForUpdate(raw json.RawMessage) (val *time.Time, changed bool, err error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil, false, nil
	}
	if trimmed == "null" {
		return nil, true, nil
	}
	var str string
	if err := json.Unmarshal(raw, &str); err != nil {
		return nil, false, ErrInvalidPublished
	}
	t, err := parseRFC3339(str)
	if err != nil {
		return nil, false, ErrInvalidPublished
	}
	return &t, true, nil
}

func parseRFC3339(s string) (time.Time, error) {
	if strings.TrimSpace(s) == "" {
		return time.Time{}, ErrInvalidPublished
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func scanArticle(row *sql.Row) (Article, error) {
	var (
		a           Article
		publishedAt sql.NullInt64
	)
	if err := row.Scan(&a.ID, &a.Title, &a.Body, &publishedAt, &a.CreatedAt, &a.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Article{}, ErrNotFound
		}
		return Article{}, err
	}
	if publishedAt.Valid {
		t := time.Unix(publishedAt.Int64, 0).UTC()
		a.PublishedAt = &t
	}
	return a, nil
}

func scanArticleRow(rows *sql.Rows) (Article, error) {
	var (
		a           Article
		publishedAt sql.NullInt64
	)
	if err := rows.Scan(&a.ID, &a.Title, &a.Body, &publishedAt, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return Article{}, err
	}
	if publishedAt.Valid {
		t := time.Unix(publishedAt.Int64, 0).UTC()
		a.PublishedAt = &t
	}
	return a, nil
}

func (s *Store) List(now time.Time, onlyPublished bool) ([]Article, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if onlyPublished {
		nowUnix := now.UTC().Unix()
		const q = `
SELECT id, title, body, published_at, created_at, updated_at
FROM articles
WHERE published_at IS NOT NULL AND published_at <= ?
ORDER BY published_at DESC, id DESC`
		rows, err = s.db.Query(q, nowUnix)
	} else {
		const q = `
SELECT id, title, body, published_at, created_at, updated_at
FROM articles
ORDER BY id DESC`
		rows, err = s.db.Query(q)
	}
	if err != nil {
		return nil, fmt.Errorf("list articles: %w", err)
	}
	defer rows.Close()

	list := make([]Article, 0)
	for rows.Next() {
		a, err := scanArticleRow(rows)
		if err != nil {
			return nil, fmt.Errorf("scan article: %w", err)
		}
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate articles: %w", err)
	}
	return list, nil
}

func (s *Store) Find(id int64, now time.Time, onlyPublished bool) (Article, error) {
	if onlyPublished {
		nowUnix := now.UTC().Unix()
		const q = `
SELECT id, title, body, published_at, created_at, updated_at
FROM articles
WHERE id = ? AND published_at IS NOT NULL AND published_at <= ?`
		return scanArticle(s.db.QueryRow(q, id, nowUnix))
	}
	const q = `
SELECT id, title, body, published_at, created_at, updated_at
FROM articles
WHERE id = ?`
	return scanArticle(s.db.QueryRow(q, id))
}

func (s *Store) Create(title, body string, publishedAt *time.Time, now time.Time) (Article, error) {
	nowUnix := now.UTC().Unix()
	var pubUnix sql.NullInt64
	if publishedAt != nil {
		pubUnix = sql.NullInt64{Int64: publishedAt.UTC().Unix(), Valid: true}
	}

	const q = `
INSERT INTO articles (title, body, published_at, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)`
	res, err := s.db.Exec(q, title, body, pubUnix, nowUnix, nowUnix)
	if err != nil {
		return Article{}, fmt.Errorf("insert article: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return Article{}, fmt.Errorf("last insert id: %w", err)
	}

	return s.Find(id, now, false)
}

func (s *Store) Update(id int64, title, body string, hasPublished bool, publishedAt *time.Time, now time.Time) (Article, error) {
	current, err := s.Find(id, now, false)
	if err != nil {
		return Article{}, err
	}

	var pubUnix sql.NullInt64
	if hasPublished {
		if publishedAt != nil {
			pubUnix = sql.NullInt64{Int64: publishedAt.UTC().Unix(), Valid: true}
		}
	} else if current.PublishedAt != nil {
		pubUnix = sql.NullInt64{Int64: current.PublishedAt.UTC().Unix(), Valid: true}
	}

	updatedUnix := now.UTC().Unix()
	if updatedUnix <= current.UpdatedAt {
		updatedUnix = current.UpdatedAt + 1
	}

	const q = `
UPDATE articles
SET title = ?, body = ?, published_at = ?, updated_at = ?
WHERE id = ?`
	if _, err := s.db.Exec(q, title, body, pubUnix, updatedUnix, id); err != nil {
		return Article{}, fmt.Errorf("update article: %w", err)
	}

	return s.Find(id, now, false)
}

func (s *Store) Delete(id int64) error {
	const q = `DELETE FROM articles WHERE id = ?`
	res, err := s.db.Exec(q, id)
	if err != nil {
		return fmt.Errorf("delete article: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
```

**3. `internal/articlestore/store_test.go` を作る**

```go
package articlestore

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open(%q) failed: %v", dbPath, err)
	}
	t.Cleanup(func() {
		_ = store.Close()
	})
	return store
}

func TestCRUDAndTimestamps(t *testing.T) {
	store := newTestStore(t)
	baseNow := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	pubTime := baseNow.Add(-1 * time.Hour)

	created, err := store.Create("初版タイトル", "初版本文", &pubTime, baseNow)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if created.ID == 0 {
		t.Fatalf("expected non-zero ID, got %d", created.ID)
	}
	if created.CreatedAt == 0 || created.UpdatedAt == 0 {
		t.Fatalf("expected non-zero created_at and updated_at, got created=%d updated=%d", created.CreatedAt, created.UpdatedAt)
	}
	if created.PublishedAt == nil || !created.PublishedAt.Equal(pubTime) {
		t.Fatalf("expected PublishedAt=%v, got %v", pubTime, created.PublishedAt)
	}

	found, err := store.Find(created.ID, baseNow, false)
	if err != nil {
		t.Fatalf("Find failed: %v", err)
	}
	if found.Title != "初版タイトル" || found.Body != "初版本文" {
		t.Fatalf("unexpected found article: %+v", found)
	}

	laterNow := baseNow.Add(10 * time.Minute)
	updated, err := store.Update(created.ID, "更新後タイトル", "更新後本文", false, nil, laterNow)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.Title != "更新後タイトル" || updated.Body != "更新後本文" {
		t.Fatalf("unexpected updated article: %+v", updated)
	}
	if updated.UpdatedAt <= created.UpdatedAt {
		t.Fatalf("expected updated_at to advance: created.UpdatedAt=%d, updated.UpdatedAt=%d", created.UpdatedAt, updated.UpdatedAt)
	}
	if updated.PublishedAt == nil || !updated.PublishedAt.Equal(pubTime) {
		t.Fatalf("expected PublishedAt preserved (%v), got %v", pubTime, updated.PublishedAt)
	}

	if err := store.Delete(created.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	_, err = store.Find(created.ID, baseNow, false)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestPublishedScopeAndOrdering(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	pastOlder := now.Add(-2 * time.Hour)
	pastNewer := now.Add(-1 * time.Hour)
	exactNow := now
	oneSecLater := now.Add(1 * time.Second)
	future := now.Add(2 * time.Hour)

	aPastOlder, err := store.Create("過去（古い）", "body", &pastOlder, now)
	if err != nil {
		t.Fatalf("create pastOlder: %v", err)
	}
	aPastNewer, err := store.Create("過去（新しい）", "body", &pastNewer, now)
	if err != nil {
		t.Fatalf("create pastNewer: %v", err)
	}
	aExactNow, err := store.Create("現在ちょうど", "body", &exactNow, now)
	if err != nil {
		t.Fatalf("create exactNow: %v", err)
	}
	_, err = store.Create("1秒後", "body", &oneSecLater, now)
	if err != nil {
		t.Fatalf("create oneSecLater: %v", err)
	}
	_, err = store.Create("未来", "body", &future, now)
	if err != nil {
		t.Fatalf("create future: %v", err)
	}
	_, err = store.Create("未公開", "body", nil, now)
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}

	published, err := store.List(now, true)
	if err != nil {
		t.Fatalf("List(onlyPublished=true) failed: %v", err)
	}

	// Expected order: exactNow (12:00:00), pastNewer (11:00:00), pastOlder (10:00:00).
	// 1s later, future, and nil must be excluded.
	if len(published) != 3 {
		t.Fatalf("expected 3 published articles, got %d (%+v)", len(published), published)
	}
	if published[0].ID != aExactNow.ID {
		t.Fatalf("expected first to be exactNow (ID=%d), got ID=%d (%s)", aExactNow.ID, published[0].ID, published[0].Title)
	}
	if published[1].ID != aPastNewer.ID {
		t.Fatalf("expected second to be pastNewer (ID=%d), got ID=%d (%s)", aPastNewer.ID, published[1].ID, published[1].Title)
	}
	if published[2].ID != aPastOlder.ID {
		t.Fatalf("expected third to be pastOlder (ID=%d), got ID=%d (%s)", aPastOlder.ID, published[2].ID, published[2].Title)
	}

	all, err := store.List(now, false)
	if err != nil {
		t.Fatalf("List(onlyPublished=false) failed: %v", err)
	}
	if len(all) != 6 {
		t.Fatalf("expected 6 total articles, got %d", len(all))
	}
}

func TestMassAssignmentAndPublishedAtTransitions(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	rawPayload := []byte(`{
		"id": 9999,
		"created_at": 1,
		"updated_at": 1,
		"title": "マスアサインメント検証",
		"body": "本文テキスト",
		"published_at": "2026-12-10T11:30:00Z"
	}`)

	var input Input
	if err := json.NewDecoder(bytes.NewReader(rawPayload)).Decode(&input); err != nil {
		t.Fatalf("decode input: %v", err)
	}

	pubAt, err := ParsePublishedAtForCreate(input.PublishedAt)
	if err != nil {
		t.Fatalf("ParsePublishedAtForCreate: %v", err)
	}

	created, err := store.Create(input.Title, input.Body, pubAt, now)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == 9999 {
		t.Fatalf("expected auto-increment ID instead of 9999")
	}
	if created.CreatedAt == 1 || created.UpdatedAt == 1 {
		t.Fatalf("expected server-set timestamps instead of 1, got created=%d updated=%d", created.CreatedAt, created.UpdatedAt)
	}
	if created.PublishedAt == nil || !created.PublishedAt.Equal(time.Date(2026, 12, 10, 11, 30, 0, 0, time.UTC)) {
		t.Fatalf("unexpected PublishedAt: %v", created.PublishedAt)
	}

	// Update omitting published_at -> keep existing published_at
	rawOmitPub := []byte(`{"title": "タイトルのみ更新", "body": "本文テキスト"}`)
	var inputOmit Input
	if err := json.NewDecoder(bytes.NewReader(rawOmitPub)).Decode(&inputOmit); err != nil {
		t.Fatalf("decode omit input: %v", err)
	}
	pubVal, hasPub, err := ParsePublishedAtForUpdate(inputOmit.PublishedAt)
	if err != nil || hasPub {
		t.Fatalf("expected hasPub=false, nil err; got hasPub=%v err=%v", hasPub, err)
	}
	updatedKeep, err := store.Update(created.ID, inputOmit.Title, inputOmit.Body, hasPub, pubVal, now.Add(5*time.Minute))
	if err != nil {
		t.Fatalf("Update keep: %v", err)
	}
	if updatedKeep.PublishedAt == nil || !updatedKeep.PublishedAt.Equal(*created.PublishedAt) {
		t.Fatalf("expected published_at preserved (%v), got %v", created.PublishedAt, updatedKeep.PublishedAt)
	}

	// Update with explicit null published_at -> unpublish (nil)
	rawNullPub := []byte(`{"title": "非公開化", "body": "本文テキスト", "published_at": null}`)
	var inputNull Input
	if err := json.NewDecoder(bytes.NewReader(rawNullPub)).Decode(&inputNull); err != nil {
		t.Fatalf("decode null input: %v", err)
	}
	pubValNull, hasPubNull, err := ParsePublishedAtForUpdate(inputNull.PublishedAt)
	if err != nil || !hasPubNull || pubValNull != nil {
		t.Fatalf("expected hasPub=true, val=nil; got hasPub=%v val=%v err=%v", hasPubNull, pubValNull, err)
	}
	updatedUnpub, err := store.Update(created.ID, inputNull.Title, inputNull.Body, hasPubNull, pubValNull, now.Add(10*time.Minute))
	if err != nil {
		t.Fatalf("Update unpublish: %v", err)
	}
	if updatedUnpub.PublishedAt != nil {
		t.Fatalf("expected PublishedAt to be nil after null update, got %v", updatedUnpub.PublishedAt)
	}
}
```

**4. `app/api/articles/route.go` を書き換える（全文）**

```go
package route

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"nextjs-go-wsl/internal/articlestore"
)

type validationErrors map[string][]string

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func validateInput(input articlestore.Input) (validationErrors, *time.Time) {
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

	pubAt, err := articlestore.ParsePublishedAtForCreate(input.PublishedAt)
	if err != nil {
		if errors.Is(err, articlestore.ErrInvalidPublished) {
			errs["published_at"] = append(errs["published_at"], "公開日時の形式が正しくありません")
		} else {
			errs["published_at"] = append(errs["published_at"], "公開日時の形式が正しくありません")
		}
	}

	return errs, pubAt
}

func GET(w http.ResponseWriter, r *http.Request) {
	store, err := articlestore.Default()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to open database"})
		return
	}

	onlyPublished := r.URL.Query().Get("all") != "1"
	list, err := store.List(time.Now().UTC(), onlyPublished)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list articles"})
		return
	}

	writeJSON(w, http.StatusOK, list)
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input articlestore.Input
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	errs, pubAt := validateInput(input)
	if len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": errs})
		return
	}

	store, err := articlestore.Default()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to open database"})
		return
	}

	created, err := store.Create(
		strings.TrimSpace(input.Title),
		strings.TrimSpace(input.Body),
		pubAt,
		time.Now().UTC(),
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create article"})
		return
	}

	writeJSON(w, http.StatusCreated, created)
}
```

**5. `app/api/articles/[id]/route.go` を書き換える（全文）**

```go
package route

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"nextjs-go-wsl/internal/articlestore"
)

type validationErrors map[string][]string

func writeItemJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func parseArticleID(raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func validateUpdateInput(input articlestore.Input) (validationErrors, bool, *time.Time) {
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

	pubAt, hasPub, err := articlestore.ParsePublishedAtForUpdate(input.PublishedAt)
	if err != nil {
		errs["published_at"] = append(errs["published_at"], "公開日時の形式が正しくありません")
	}

	return errs, hasPub, pubAt
}

func GET(w http.ResponseWriter, r *http.Request) {
	id, ok := parseArticleID(r.PathValue("id"))
	if !ok {
		writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
		return
	}

	store, err := articlestore.Default()
	if err != nil {
		writeItemJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to open database"})
		return
	}

	onlyPublished := r.URL.Query().Get("all") != "1"
	article, err := store.Find(id, time.Now().UTC(), onlyPublished)
	if err != nil {
		if errors.Is(err, articlestore.ErrNotFound) {
			writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
			return
		}
		writeItemJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get article"})
		return
	}

	writeItemJSON(w, http.StatusOK, article)
}

func PUT(w http.ResponseWriter, r *http.Request) {
	id, ok := parseArticleID(r.PathValue("id"))
	if !ok {
		writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
		return
	}

	var input articlestore.Input
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeItemJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	errs, hasPub, pubAt := validateUpdateInput(input)
	if len(errs) > 0 {
		writeItemJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": errs})
		return
	}

	store, err := articlestore.Default()
	if err != nil {
		writeItemJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to open database"})
		return
	}

	updated, err := store.Update(
		id,
		strings.TrimSpace(input.Title),
		strings.TrimSpace(input.Body),
		hasPub,
		pubAt,
		time.Now().UTC(),
	)
	if err != nil {
		if errors.Is(err, articlestore.ErrNotFound) {
			writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
			return
		}
		writeItemJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update article"})
		return
	}

	writeItemJSON(w, http.StatusOK, updated)
}

func DELETE(w http.ResponseWriter, r *http.Request) {
	id, ok := parseArticleID(r.PathValue("id"))
	if !ok {
		writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
		return
	}

	store, err := articlestore.Default()
	if err != nil {
		writeItemJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to open database"})
		return
	}

	if err := store.Delete(id); err != nil {
		if errors.Is(err, articlestore.ErrNotFound) {
			writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
			return
		}
		writeItemJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete article"})
		return
	}

	writeItemJSON(w, http.StatusOK, map[string]string{"deleted": strconv.FormatInt(id, 10)})
}
```

**6. `lib/articles.ts` を書き換える（全文）**

```ts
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
```

**7. 画面を作る・書き換える（全文）**

`app/articles/page.tsx`（公開済み一覧）

```tsx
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
```

`app/articles/[id]/page.tsx`（詳細）

```tsx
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
```

`app/articles/admin/page.tsx`（新規。管理一覧）

```tsx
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
```

`app/articles/new/ArticleForm.tsx`（公開日時の欄を追加）

```tsx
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
```

`app/articles/[id]/edit/page.tsx`（新規。編集画面）

```tsx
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
```

`app/articles/[id]/edit/EditForm.tsx`（新規。更新と削除）

```tsx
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
```

**8. テスト・静的解析・ビルドを確認する**

```bash
gofmt -l .
go vet ./...
go test ./...
pnpm run lint
pnpm run build
```

すべてエラーなく終われば成功（ビルドでは `✓ goRoutes` の実験的機能の表示が出る）。`gofmt -l .` は、何も表示されなければ整形済み。

**9. 開発サーバーを起動して `curl` で確認する**

```bash
pnpm run dev
```

別のターミナルで、次を実行する。

```bash
# 1. 空の一覧
curl -sS http://localhost:3000/api/articles

# 2. 空送信と不正な日時 → 422（id と created_at を混ぜても無視される）
curl -sS -w "\n%{http_code}\n" -X POST -H "Content-Type: application/json" -d '{"title":"","body":"","published_at":"invalid-date","id":999,"created_at":1}' http://localhost:3000/api/articles

# 3. 未公開・公開済み・公開予定の3件を作成
curl -sS -X POST -H "Content-Type: application/json" -d '{"title":"下書き記事","body":"下書き本文"}' http://localhost:3000/api/articles
curl -sS -X POST -H "Content-Type: application/json" -d '{"title":"公開記事","body":"公開本文123456789012345678901234567890","published_at":"2026-01-01T00:00:00Z"}' http://localhost:3000/api/articles
curl -sS -X POST -H "Content-Type: application/json" -d '{"title":"未来記事","body":"未来本文","published_at":"2099-01-01T00:00:00Z"}' http://localhost:3000/api/articles

# 4. 公開済みだけ / 全件
curl -sS http://localhost:3000/api/articles
curl -sS "http://localhost:3000/api/articles?all=1"

# 5. 公開日時を null にして更新 → 未公開に戻り、公開一覧から消える
curl -sS -X PUT -H "Content-Type: application/json" -d '{"title":"公開記事更新","body":"公開本文123456789012345678901234567890","published_at":null}' http://localhost:3000/api/articles/2
curl -sS http://localhost:3000/api/articles

# 6. 画面
curl -sS -o /dev/null -w "admin:%{http_code} " http://localhost:3000/articles/admin
curl -sS -o /dev/null -w "new:%{http_code} " http://localhost:3000/articles/new
curl -sS -o /dev/null -w "show2:%{http_code} " http://localhost:3000/articles/2
curl -sS -o /dev/null -w "edit2:%{http_code}\n" http://localhost:3000/articles/2/edit

# 7. 削除
curl -sS -X DELETE http://localhost:3000/api/articles/1
curl -sS -X DELETE http://localhost:3000/api/articles/2
curl -sS -X DELETE http://localhost:3000/api/articles/3
curl -sS http://localhost:3000/api/articles
```

期待する結果は、次のとおり。

- 1：`[]`
- 2：`422`（`{"errors":{"body":["本文は必須です"],"published_at":["公開日時の形式が正しくありません"],"title":["タイトルは必須です"]}}`）
- 3：`id` が 1・2・3 の記事が返る（`published_at` は `null`、2026-01-01、2099-01-01。`id` や `created_at` は、送った値ではなく採番と現在時刻）
- 4：公開済みだけの一覧は `id` 2 の1件、`?all=1` は 3・2・1 の3件
- 5：更新後の `published_at` が `null`、続く公開一覧は `[]`
- 6：すべて `200`（`/articles/2` は、この時点で未公開だが、Suspense で中身を流すため、ステータスは 200 のまま。記事の有無は、画面の中身で確認する）
- 7：`{"deleted":"1"}`、`{"deleted":"2"}`、`{"deleted":"3"}` のあと、`[]`

**10. ブラウザで確認する**

- `http://localhost:3000/articles/new` で、下書き（公開日時なし）・公開済み・公開予定の3件を作る
- `/articles` に、公開済みの記事だけが並ぶ
- `/articles/[id]` で、公開済みの記事が表示される
- `/articles/admin` に、「未公開」「公開中」「公開予定」のバッジが付いた全件が並ぶ
- `/articles/[id]/edit` で、更新と削除ができる。更新後も公開日時が保たれ、欄を空にして保存すると「未公開」になる

**11. 開発サーバーを止め、確認用のデータを消す**

`Ctrl+C` で止める。止まらないときは、`ss -ltnp` で `:3000` を握っているプロセスの PID を確認して `kill` する（`next-server` の子プロセスが残ることがあるので、解放を確認する）。確認で作った記事が入った `data/app.db` は、削除しておく。

---

## ライセンス

この README は自由にご利用ください。
