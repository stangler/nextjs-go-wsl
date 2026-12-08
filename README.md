# Next.js + Go 学習リポジトリ（WSL環境）

Next.js 16.5 の実験的機能「Go Route Handlers（`route.go`）」を WSL 上で動かして学ぶためのリポジトリです。画面は従来どおり Next.js（React / TypeScript）、API は Go で書きます。学習ダッシュボードで進めた内容のメモをここに残します。

- 対象：Next.js 16.5.0（Go Route Handlers は実験的機能で、公式は本番利用を推奨していません。API や設定は今後変わる可能性があります）
- 参考：[route.go（公式ドキュメント）](https://nextjs.org/docs/app/api-reference/file-conventions/route-go)
- 姉妹リポジトリ：[nextjs-wsl](https://github.com/stangler/nextjs-wsl)（同じ Next.js を TypeScript だけで進めたもの）
- 学習の進め方：ダッシュボードのモジュール順に、1日1時間ペースを目安
- 進捗サマリ：**1 / 14 モジュール完了**（フェーズ1 進行中）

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

---

## ライセンス

この README は自由にご利用ください。
