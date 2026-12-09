# Next.js + Go 学習リポジトリ（WSL環境）

Next.js 16.5 の実験的機能「Go Route Handlers（`route.go`）」を WSL 上で動かして学ぶためのリポジトリです。画面は従来どおり Next.js（React / TypeScript）、API は Go で書きます。学習ダッシュボードで進めた内容のメモをここに残します。

- 対象：Next.js 16.5.0（Go Route Handlers は実験的機能で、公式は本番利用を推奨していません。API や設定は今後変わる可能性があります）
- 参考：[route.go（公式ドキュメント）](https://nextjs.org/docs/app/api-reference/file-conventions/route-go)
- 姉妹リポジトリ：[nextjs-wsl](https://github.com/stangler/nextjs-wsl)（同じ Next.js を TypeScript だけで進めたもの）
- 学習の進め方：ダッシュボードのモジュール順に、1日1時間ペースを目安
- 進捗サマリ：**2 / 14 モジュール完了**（フェーズ1 進行中）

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

---

## ライセンス

この README は自由にご利用ください。
