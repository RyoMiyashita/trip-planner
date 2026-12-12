# CLAUDE.md

このファイルは、このリポジトリで作業する AI コーディングエージェント向けの実行ガイドです。
`README.md` の内容を前提に、実装・レビュー時の必須ルールを定義します。

## プロジェクト概要

- サービス: Trip Planner / Travel Group App
- 目的: 旅行・遊びの計画から共有、当日運用、思い出の保存までを一気通貫で支援する
- 構成: モノレポ（`apps/web` / `apps/api` / `docs`）

## 必須ルール

- **API の追加・変更は必ず OpenAPI First で進める。** `docs/api/openapi.yaml` を先に更新し、`ogen`（バックエンド）/ `orval`（フロントエンド）でコード生成してから実装する。OpenAPI 定義を経由しない手動実装は禁止。
- **DB スキーマ変更は `apps/api/schema.sql` を唯一の情報源とする。** 変更手順:
  1. `apps/api/schema.sql` を編集する
  2. `cd apps/api && atlas migrate diff <migration_name> --env local` でマイグレーションファイルを生成する（`migrations/` 配下 + `atlas.sum` が更新される）
  3. `make migrate-up` で適用する
  4. `cd apps/api && sqlc generate` で `internal/dbgen` を再生成する
- **生成コードは直接編集しない。** `internal/ogen`（OpenAPI から生成）、`internal/dbgen`（schema.sql + queries から sqlc が生成）、フロントエンドの orval 生成物が対象。修正が必要な場合は生成元（`openapi.yaml` / `schema.sql` / `queries/*.sql`）を直して再生成する。
- **新規機能・バグ修正・既存挙動の変更には対応するテストを必ず追加・更新する。** テストが書けない場合は、理由と代替の検証手順を明記する。
- **push / PR 提出前に lint・format を必ず実行し、エラーがないことを確認する。** `lefthook` の pre-commit フックで `apps/web` の lint/format check と `apps/api` の golangci-lint/gofmt check が走る。フックをスキップしない。

## コーディング規約

### やること

- 実装前に方針・設計を整理し、既存の設計方針（`internal/domain`, `usecase`, `repository`, `handler`）に合わせる
- ライブラリ・フレームワークが提供する機能を使い切る（`ogen`/`sqlc`/`orval` の生成物、`sqlx`, TanStack Query 等）
- 既にある関数・ユーティリティを再利用する
- マジックナンバーには意味のある名前を付けて定数化する
- React コンポーネントは表示に専念させ、API 呼び出し・状態管理ロジックは `apps/web/src/hooks`, `apps/web/src/api` に置く

### やらないこと

- 計画なしにコードを書く
- 生成コード（`internal/ogen`, `internal/dbgen`, フロントエンドの生成型・クライアント）を直接編集する
- 既存の処理と同じことを別の方法で再実装する
- 既に使っているもので実現できるのに新しいパッケージやツールを導入する
- 不要なリファクタや無関係なファイル変更を混ぜる
- 仕様判断が必要な点を推測で確定する（確認を取る）

## Tech Stack

| カテゴリ | 技術 | 用途 |
|---|---|---|
| Frontend | React 19 + TypeScript + Vite | UI |
| Frontend | TanStack Query | サーバーステート管理 |
| Frontend | Zustand | クライアントステート管理 |
| Frontend | React Hook Form + Zod | フォーム・バリデーション |
| Frontend | Radix UI + Tailwind CSS | UI コンポーネント・スタイリング |
| Frontend | orval | OpenAPI からクライアント・型を生成 |
| Backend | Go | API サーバー |
| Backend | ogen | OpenAPI からサーバーコードを生成 |
| Backend | sqlx | DB アクセス |
| Backend | sqlc | SQL からタイプセーフな Go コードを生成 |
| Backend | golang-jwt | 認証（JWT） |
| Backend | OpenTelemetry | 計装 |
| Database | MySQL 8 | メインDB |
| Migration | Atlas | `schema.sql` ベースのマイグレーション生成・適用 |
| Infra | AWS | 本番インフラ |
| Local dev | Docker Compose | ローカル MySQL |
| Lint / Format | Biome (web) / golangci-lint + gofmt (api) | 静的解析・整形 |
| Git hooks | lefthook | pre-commit で lint / format check |

## ディレクトリ構成

```
apps/
├── api/                        # Go バックエンド
│   ├── cmd/
│   │   ├── server/main.go      # API サーバーエントリポイント
│   │   └── migrate/main.go     # マイグレーション実行 (up/down/baseline)
│   ├── internal/
│   │   ├── domain/             # ドメインモデル
│   │   ├── usecase/            # ユースケース（ビジネスロジック）
│   │   ├── repository/         # DB アクセス層（dbgen を利用）
│   │   ├── handler/             # ogen インターフェースの実装
│   │   ├── middleware/          # ミドルウェア（logging 等）
│   │   ├── infrastructure/
│   │   ├── config/               # 環境変数ロード
│   │   ├── ogen/                 # openapi.yaml から生成されたサーバーコード（編集禁止）
│   │   └── dbgen/                # queries/*.sql + schema.sql から sqlc が生成した Go コード（編集禁止）
│   ├── migrations/               # Atlas が生成するマイグレーション SQL + atlas.sum
│   ├── queries/                  # sqlc 用の SQL クエリ定義
│   ├── schema.sql                # DB スキーマの唯一の情報源
│   ├── atlas.hcl                 # Atlas 設定
│   └── sqlc.yaml                 # sqlc 設定
└── web/                         # React フロントエンド
    └── src/
        ├── api/                  # orval 生成物 + fetch ラッパー
        ├── components/
        ├── hooks/                # カスタムフック（API 呼び出しロジック等）
        ├── pages/
        ├── lib/
        ├── styles/
        └── types/                # orval 生成の型
docs/
└── api/openapi.yaml              # API 契約の唯一の情報源
docker-compose.yml                 # ローカル MySQL
Makefile                            # 開発コマンド集約
lefthook.yml                        # pre-commit フック定義
```

## コマンド

ルートの `Makefile` に開発用コマンドを集約。基本的にルートから `make <target>` で実行する。

```bash
make up               # Docker コンテナ起動（MySQL）
make down             # Docker コンテナ停止
make setup            # up + migrate-up（初回セットアップ）
make migrate-up       # マイグレーション適用
make migrate-down     # マイグレーションロールバック
make generate-api     # openapi.yaml から ogen でサーバーコード生成
make generate-client  # openapi.yaml から orval でクライアントコード生成
make dev-api          # API サーバー起動
make dev-web          # フロントエンド dev サーバー起動
```

### DB スキーマ変更（Atlas + sqlc）

```bash
# 1. apps/api/schema.sql を編集

# 2. マイグレーションファイル生成
cd apps/api && atlas migrate diff <migration_name> --env local

# 3. マイグレーション適用
make migrate-up

# 4. sqlc でタイプセーフな Go コードを再生成
cd apps/api && sqlc generate
```

### テスト・静的解析・フォーマット

- Backend テスト: `cd apps/api && go test ./...`
- Backend 静的解析: `cd apps/api && go vet ./...`
- Backend lint: `cd apps/api && GOLANGCI_LINT_CACHE=../../.cache/golangci-lint golangci-lint run ./...`
- Backend フォーマット: `cd apps/api && gofmt -w $(git ls-files '*.go')`
- Frontend ビルド確認: `cd apps/web && npm run build`
- Frontend lint: `cd apps/web && npm run lint`
- Frontend format: `cd apps/web && npm run format`
- Frontend format check: `cd apps/web && npm run format:check`
- Git hooks インストール: `lefthook install`

## アーキテクチャ

### apps/api の設計方針

- レイヤー構成: `domain` → `usecase` → `repository` / `handler`
  - `domain`: ドメインモデル・値オブジェクト
  - `usecase`: ビジネスロジック。`repository` を呼び出す
  - `repository`: DB アクセス。`internal/dbgen`（sqlc 生成コード）を利用する
  - `handler`: `internal/ogen` が定義するインターフェースの実装。リクエスト/レスポンスの変換と `usecase` 呼び出しに専念する
- ルーティング・リクエスト/レスポンス型は `ogen` が `docs/api/openapi.yaml` から生成する。手動でルーティングを書かない
- クエリは `queries/*.sql` に SQL として書き、`sqlc` が型安全な Go コードを `internal/dbgen` に生成する。ORM は使わない
- 認証は JWT（`golang-jwt`）

### apps/web の設計方針

- `src/api/` にリソース別の fetch 関数・型を集約する（orval 生成物 + 薄いラッパー）。コンポーネントから直接 `fetch`/`axios` を呼ばない
- サーバーステートは TanStack Query（`useQuery`/`useMutation`）で管理する
- クライアントステートは Zustand
- フォームは React Hook Form + Zod
- コンポーネントは表示に専念させ、API 呼び出し・状態管理ロジックは `hooks/` に置く

## 環境変数

`apps/api/.env`（`.env.example` から作成）

- `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_PASSWORD` / `DB_NAME` — MySQL 接続情報
- `JWT_SECRET` — JWT 署名キー（本番では長いランダム文字列に必ず変更する）
- `SERVER_PORT` / `SERVER_HOST` — API サーバーのリッスン設定

## 完了条件

以下を満たしたときのみ「完了」とする。

- 要件を満たす実装が存在する
- テストを追加/更新し、結果が成功している
- lint / format を実行し、問題が解消されている
- 変更内容と検証内容を簡潔に説明できる
