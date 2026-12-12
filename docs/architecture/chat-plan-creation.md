# チャットでプランの土台を作る（設計）

最終更新: 2026-12-12 / 状態: 設計 + ドメイン層のみ実装済み

[ロードマップ](../product/roadmap.md) フェーズ 1 の設計です。

## やること

ユーザーが行きたい旅を文章で伝えると、AI がプランの下書き（基本情報 + 日ごとのアクティビティ）を返す。
会話を続けて下書きを直し、納得したら保存する。保存後は既存の編集画面でそのまま編集できる。

## 方針

- **下書きはサーバーに保存しない。** 会話と下書きはクライアントが持ち、毎回リクエストに載せる。
  DB スキーマを変えずに始められ、途中でやめた下書きが残らない。会話履歴の保存は旅のチャット（フェーズ 3）で扱う
- **AI の出力は信用しない。** 下書きは必ずドメイン層の `PlanDraft.Normalize()` を通してから返す・保存する
- **AI の提供元は差し替えられるようにする。** ユースケースは `PlanDraftGenerator` インターフェースにだけ依存し、テストは偽物で回す
- **保存は 1 トランザクション。** プランとアクティビティを同時に作り、途中で失敗したら何も残さない
- **作成者が確認してから保存する。** AI が勝手にプランを作ることはない

## API（`docs/api/openapi.yaml` に追加する予定の内容）

### `POST /api/v1/plan-drafts/chat`（要認証、operationId: `chatPlanDraft`）

リクエスト:

```json
{
  "messages": [
    { "role": "user", "content": "来月 2 泊 3 日で長野。温泉と蕎麦。予算 5 万" }
  ],
  "draft": null
}
```

- `messages`: これまでの会話（`user` / `assistant`）。最後は `user`
- `draft`: いま画面にある下書き。初回は省略。2 回目以降は載せて「これを直して」と頼む

レスポンス 200:

```json
{
  "reply": "2 泊 3 日で組みました。2 日目は上高地にしています。",
  "draft": { "title": "長野 温泉と蕎麦の旅", "...": "..." }
}
```

- `reply`: 画面に出す AI の返事。情報が足りないときは質問だけが返り、`draft` は前のまま
- エラー: 400（入力不正）、401、429（利用上限）、503 `AI_UNAVAILABLE`（AI のキーが未設定、または提供元の障害）

### `POST /api/v1/plan-drafts/commit`（要認証、operationId: `commitPlanDraft`）

リクエスト: `{ "draft": PlanDraft, "visibility": "private" }`（`visibility` 省略時は `private`）

レスポンス 201: 既存の `PlanResponse`。フロントはそのままプラン詳細へ遷移する。

### `PlanDraft`

| フィールド | 型 | 備考 |
|---|---|---|
| `title` | string | 必須、255 文字まで |
| `description` | string | 任意 |
| `destination` | string | 任意、255 文字まで |
| `start_date` / `end_date` | date | 任意。アクティビティがあるプランを保存するときは `start_date` が必須 |
| `budget` | integer | 任意、0 以上（円） |
| `activities` | PlanDraftActivity[] | 100 件まで |

### `PlanDraftActivity`

| フィールド | 型 | 備考 |
|---|---|---|
| `day` | integer | 1 始まり。`start_date` から数えた日 |
| `start_time` / `end_time` | string | `HH:MM`、任意 |
| `title` | string | 必須 |
| `description` / `location` / `memo` | string | 任意 |
| `category` | enum | 既存の `PlanActivity.category` と同じ 7 種 |
| `estimated_cost` | integer | 任意、0 以上（円） |

日付ではなく `day` で持つのは、「日程は未定だけど 2 泊 3 日」という下書きを作れるようにするため、
また開始日をずらしたときに全アクティビティが一緒に動くようにするため。
保存時に `start_date + (day - 1)` を `plan_activities.date` に、同じ日の中の並び順を `sort_order` に入れる。

## 正規化（`domain.PlanDraft.Normalize`）

実装済み: `apps/api/internal/domain/plan_draft.go`

- 文字列の前後の空白を落とし、DB の列に入る長さに切る
- タイトルが空のアクティビティ、`day` が範囲外（1 未満、60 超）のアクティビティは捨てる
- 知らないカテゴリは `activity` にする
- 時刻は `HH:MM` に揃える。読めない時刻、開始より前の終了時刻は空にする
- 負の金額は空にする
- 日付として読めない `start_date` / `end_date` は空にする
- `end_date` が最終日のアクティビティより前なら、最終日まで延ばす
- アクティビティを日 → 開始時刻の順に並べる（時刻なしは同じ日の最後、元の順を保つ）
- 100 件を超えた分は捨てる

## バックエンドの構成

```
handler/plan_draft_handler.go     ogen のハンドラ実装（変換のみ）
usecase/plan_draft_usecase.go     Chat / Commit。PlanDraftGenerator に依存
usecase/plan_draft_generator.go   インターフェース定義
infra/ai/claude_generator.go      Claude API による実装（公式 Go SDK）
domain/plan_draft.go              下書きの型、正規化、検証  ← 実装済み
```

`PlanDraftGenerator`:

```go
type PlanDraftGenerator interface {
    Generate(ctx context.Context, in GenerateInput) (GenerateOutput, error)
}

type GenerateInput struct {
    Messages []ChatMessage      // 会話
    Draft    *domain.PlanDraft  // いまの下書き（なければ nil）
    Today    time.Time          // 「来月」などを解決するため
}

type GenerateOutput struct {
    Reply string
    Draft *domain.PlanDraft     // 変更がなければ nil
}
```

AI 実装のメモ:

- 下書きはツール呼び出し（スキーマ固定）で受け取り、自由文から JSON を切り出すことはしない
- 今日の日付はシステムプロンプトではなく会話側に入れる（プロンプトキャッシュを壊さないため）
- API キーとモデル名は環境変数。キーが未設定なら 503 を返し、サーバー自体は起動する
- 応答の `stop_reason` を確認し、拒否・途中打ち切りはエラーとして扱う
- 1 リクエストあたりの会話の長さと、ユーザーごとの 1 日の回数に上限を置く

## フロントの構成

- `/plans/new` をチャット画面にする。左（スマホでは上）に会話、右に下書きのプレビュー
- 既存のフォームは `/plans/new/manual` に移し、チャット画面から「手動で作る」で行ける
- 「このプランで保存」で commit → プラン詳細へ。以降の編集は既存の `PlanActivitiesSection`
- AI が使えないとき（503）はフォームへの導線を出す

## テスト

- ドメイン: `Normalize` / 検証の表形式テスト（実装済み）
- ユースケース: 偽の `PlanDraftGenerator` で Chat、sqlmock か実 DB で Commit のトランザクション
- ハンドラ: 認証なし 401、キー未設定 503
- AI 実装そのものは実 API を叩かず、リクエスト組み立てと応答の変換だけを単体テストする

## 実装の順番

1. ドメイン層（`PlanDraft` と正規化）← 済
2. OpenAPI に 2 エンドポイントを追加し、ogen を再生成
3. Commit（AI なしで動く。下書き JSON を手で投げて保存できる）
4. `PlanDraftGenerator` と Chat、Claude API 実装
5. フロントのチャット画面と導線の入れ替え
6. 自分のプラン一覧、利用回数の上限

## 未決定

- AI の提供元・モデル・月の費用上限（有料。持ち主の判断）
- 下書きをブラウザに一時保存するか（リロードで消えないように）
- 生成中の表示をストリーミングにするか（最初は一括応答で始める想定）
