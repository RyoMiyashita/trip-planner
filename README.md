# Trip Planner / Travel Group App

AI と一緒に遊び・旅行プランを作成し、仲間と共有・共同編集・思い出の記録までできる Web アプリです。

## 概要

このアプリは、旅行や遊びの計画を「考えるところ」から「共有」「当日の進行」「思い出の保存・公開」までを一気通貫で支援するためのサービスです。

従来、旅行や遊びの計画は以下のような複数ツールに分散しがちでした。

- 行き先の検討: SNS / ブログ / 検索
- 旅程の整理: メモ / Notion / スプレッドシート
- 参加者とのやり取り: LINE / Discord / Slack
- 写真共有: Google Photos / Instagram
- 振り返り: アルバムアプリ / SNS 投稿

このアプリでは、それらをひとつの体験にまとめます。

## できること

### 1. 旅行プラン・旅のしおり作成
- 日程、目的地、移動、宿泊、予算、持ち物などをまとめたプランを作成
- 旅のしおりとして時系列で整理
- 公開 / 非公開 / 限定共有に対応

### 2. AI によるプラン作成支援
- 行き先候補の提案
- 日程に応じた旅程の自動生成
- 雨天時の代替案の提案
- 予算に合わせたプラン調整
- グループ構成（友人、カップル、家族など）に合わせた提案

### 3. プラン共有
- 作成したプランを他ユーザーへ共有
- 他人の公開プランを閲覧
- 人気プランや参考になるしおりを見つけられる

### 4. 共有プランをベースに自分用プランを作成
- 公開されたプランを複製
- 行き先や日程を変えて自分たち向けにカスタマイズ
- テンプレート感覚で再利用可能

### 5. 旅行グループ機能
- 複数人で旅行グループを作成
- メンバー招待
- 旅行単位でメンバー管理

### 6. グループでスケジュール共有
- 当日の予定をタイムライン形式で共有
- 集合時間、移動、チェックイン、観光予定を整理
- 参加者全員が同じプランを見られる

### 7. グループチャット
- 旅行ごとのチャット
- 相談、調整、連絡に利用
- プランやスポットと紐づいた会話を扱える設計を想定

### 8. 写真・動画共有
- グループ内で写真・動画をアップロード
- 旅行中の記録を一箇所に集約
- 思い出の振り返りがしやすい

### 9. 旅のアルバム作成
- 写真・動画・コメントをまとめてアルバム化
- 旅行終了後に見返せる
- タイムラインやスポットごとに整理可能

### 10. SNS 共有
- 作成した旅のアルバムを SNS 共有
- 楽しかった旅行を外部へ発信
- 将来的には共有ページの生成や OG 画像対応も想定

---

## 想定ユーザー

- 友人同士で遊び・旅行の計画を立てる人
- 毎回ゼロから旅程を考えるのが面倒な人
- 他人の旅行プランを参考にしたい人
- 旅行中の情報共有をスムーズにしたいグループ
- 写真共有やアルバム作成までまとめたい人

---

## 目指す価値

- 計画の手間を減らす
- 旅行前の相談を楽しくする
- 当日の迷いを減らす
- 旅行後の思い出共有まで完結させる
- 「誰かの良いプラン」が次の誰かの出発点になる

---

## 技術スタック

- Frontend: React.js
- Backend: Go
- Database: MySQL
- Infrastructure: AWS
- Repository: Monorepo

---

## 開発ツール / コード品質

- Frontend lint: Biome
- Frontend formatter: Biome
- Backend lint: golangci-lint
- Backend formatter: gofmt（必要に応じて gofumpt）
- pre-commit hook: lefthook

### よく使うコマンド

- Frontend lint: `cd apps/web && npm run lint`
- Frontend format: `cd apps/web && npm run format`
- Frontend format check: `cd apps/web && npm run format:check`
- Backend lint: `cd apps/api && GOLANGCI_LINT_CACHE=../../.cache/golangci-lint golangci-lint run ./...`
- Backend format: `cd apps/api && gofmt -w $(git ls-files '*.go')`
- lefthook install: `lefthook install`

---

## アーキテクチャ方針

このプロジェクトはモノリポ構成を採用します。  
フロントエンド、バックエンド、インフラ定義、共通スキーマや API 契約を 1 つのリポジトリで管理することで、以下を狙います。

- 開発体験の統一
- フロント / バック / インフラの変更をまとめてレビュー可能
- 共通型・API 契約の管理をしやすくする
- CI/CD をシンプルに保つ

### API 開発方針（OpenAPI First）

このプロジェクトでは、API 実装を **OpenAPI 定義を唯一の契約（Single Source of Truth）** として進めます。  
API を作るときは、まず `docs/api/openapi.yaml` を更新し、その定義からコードを生成して開発します。

- OpenAPI 定義を先に作成・更新する
- Backend（Go）は `ogen` でサーバーコードを生成する
- Frontend（React）は `orval` で API クライアントコードを生成する
- 生成されたコードをベースに、業務ロジックや画面実装を追加する

この運用により、フロントエンドとバックエンドの契約不整合を減らし、レビューと変更影響の把握をしやすくします。

#### API 追加・変更の基本フロー

1. `docs/api/openapi.yaml` に API 仕様を追加・変更
2. `ogen` / `orval` でコード生成
3. 生成コードをベースに実装（usecase、repository、UI 側の利用など）
4. テスト・動作確認後に PR 作成

---

## ディレクトリ構成

```txt
.
├── README.md
├── .editorconfig
├── .gitignore
├── .mise.toml                 # 開発ツールのバージョン管理（任意）
├── Makefile                   # 開発・ビルド・テスト用コマンド
├── docker-compose.yml         # ローカル開発用（MySQL など）
├── docs/                      # 仕様書・設計ドキュメント
│   ├── product/
│   │   ├── overview.md
│   │   ├── roadmap.md
│   │   └── mvp.md
│   ├── architecture/
│   │   ├── system-design.md
│   │   ├── backend.md
│   │   ├── frontend.md
│   │   └── infrastructure.md
│   └── api/
│       └── openapi.yaml
├── apps/
│   ├── web/                   # React.js フロントエンド
│   │   ├── app/
│   │   ├── components/
│   │   ├── features/
│   │   ├── lib/
│   │   ├── hooks/
│   │   ├── styles/
│   │   ├── public/
│   │   ├── package.json
│   │   └── tsconfig.json
│   └── api/                   # Go バックエンド
│       ├── cmd/
│       │   └── server/
│       │       └── main.go
│       ├── internal/
│       │   ├── domain/
│       │   ├── usecase/
│       │   ├── handler/
│       │   ├── repository/
│       │   ├── middleware/
│       │   ├── infrastructure/
│       │   └── config/
│       ├── pkg/
│       ├── migrations/
│       ├── go.mod
│       └── go.sum
├── packages/
│   ├── types/                 # 共通型定義
│   ├── config/                # eslint, prettier, tsconfig など共有設定
│   └── ui/                    # 共通 UI コンポーネント（必要に応じて）
├── infra/
│   ├── terraform/             # AWS インフラ定義
│   │   ├── envs/
│   │   │   ├── dev/
│   │   │   ├── stg/
│   │   │   └── prod/
│   │   └── modules/
│   │       ├── network/
│   │       ├── app/
│   │       ├── db/
│   │       ├── storage/
│   │       └── cdn/
│   └── aws/
│       └── diagrams/
├── scripts/
│   ├── setup.sh
│   ├── dev.sh
│   └── ci/
└── .github/
    └── workflows/
        ├── web-ci.yml
        ├── api-ci.yml
        └── infra-ci.yml