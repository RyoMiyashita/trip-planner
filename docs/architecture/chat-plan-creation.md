# チャットでプランの土台を作る（設計）

最終更新: 2026-12-12 / 状態: API とチャット画面を実装済み（実際の DB と AI につないだ確認はまだ）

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

## API（`docs/api/openapi.yaml` に定義済み）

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

- `messages`: これまでの会話（`user` / `assistant`）。最後は `user`。40 件まで、1 件 4000 文字まで
- `draft`: いま画面にある下書き。初回は省略。2 回目以降は載せて「これを直して」と頼む

レスポンス 200:

```json
{
  "reply": "2 泊 3 日で組みました。2 日目は上高地にしています。",
  "draft": { "title": "長野 温泉と蕎麦の旅", "...": "..." }
}
```

- `reply`: 画面に出す AI の返事
- `draft`: 正規化済みのいまの下書き。AI が質問だけを返したときは、送った下書きがそのまま返る。まだ下書きがなければ省略
- エラー: 400 `BAD_REQUEST`（入力不正）、401、429 `RATE_LIMITED`（1 日の利用上限）、503 `AI_UNAVAILABLE`（AI のキーが未設定、または提供元の障害）。提供元のエラー文はログにだけ出し、クライアントには返さない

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

実装: `apps/api/internal/domain/plan_draft.go`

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
handler/plan_draft_handler.go            ogen のハンドラ実装（変換とエラーの対応付けのみ）
usecase/plan_draft_usecase.go            Chat / Commit と、依存するインターフェースの定義
usecase/ai_daily_limiter.go              ユーザーごとの 1 日の回数上限（メモリ内）
repository/plan_draft_repository.go      プランとアクティビティを 1 トランザクションで保存
infrastructure/ai/claude_generator.go    Claude API による実装（公式 Go SDK）
infrastructure/ai/prompt.go              システムプロンプトとツールのスキーマ
domain/plan_draft.go                     下書きの型、正規化、検証
```

ユースケースが依存するインターフェース（`usecase/plan_draft_usecase.go`）:

```go
type PlanDraftGenerator interface {
    Generate(ctx context.Context, in PlanDraftGenerateInput) (PlanDraftGenerateOutput, error)
}

type PlanDraftGenerateInput struct {
    Messages []PlanDraftChatMessage // 会話
    Draft    *domain.PlanDraft      // いまの下書き（なければ nil）
    Today    time.Time              // 「来月」などを解決するため
}

type PlanDraftGenerateOutput struct {
    Reply string
    Draft *domain.PlanDraft // 変更がなければ nil
}

type PlanDraftStore interface { /* CreatePlanWithActivities */ }
type PlanFinder interface { /* FindByID */ }
type AIRateLimiter interface { /* Allow(userID, now) bool */ }
```

AI 実装のメモ:

- 1 回のチャット送信につき API 呼び出しは 1 回。下書きはツール呼び出し（`update_plan_draft`、strict なスキーマ）で受け取り、自由文から JSON を切り出すことはしない
- 今日の日付といまの下書きは、システムプロンプトではなく最新のユーザー発言に付ける（プロンプトキャッシュを壊さないため）
- 応答の `stop_reason` を確認する。拒否は決まった文面の返事にして下書きは変えない。途中打ち切りはエラーにする
- 安全判定で拒否されたときに別モデルへ切り替える仕組み（サーバー側のフォールバック）を有効にしている
- リクエストのタイムアウトは 3 分

環境変数（`apps/api/.env.example` に記載）:

| 変数 | 既定値 | 説明 |
|---|---|---|
| `ANTHROPIC_API_KEY` | なし | 未設定だとチャットは 503 を返す。サーバーは起動し、保存（commit）とフォームは動く |
| `ANTHROPIC_MODEL` | `claude-opus-5-5` | 使うモデル |
| `AI_DAILY_LIMIT` | 50 | ユーザーごとの 1 日のチャット回数。0 で AI を止める |

回数上限はメモリ内で数えているので、サーバーを再起動すると戻り、複数台構成では台ごとの上限になる。
公開前に DB か Redis で数える形に直す。

## フロントの構成

```
pages/ChatPlanPage.tsx            チャット画面（/plans/new）
components/PlanDraftPreview.tsx   下書きのプレビュー。タイトルと開始日はその場で直せる
lib/planDraft.ts                  日付の計算、日ごとのグループ分け、保存できるかの判定など（React に依存しない）
lib/activityCategory.ts           カテゴリのアイコン・ラベル・色（既存の編集画面と共有）
hooks/api.ts                      useChatPlanDraft / useCommitPlanDraft
```

- `/plans/new` がチャット画面。左（スマホでは上）に会話、右に下書きのプレビュー
- 既存のフォームは `/plans/new/manual` に移し、チャット画面から「フォームで作る」で行ける
- 「このプランで保存」で commit → プラン詳細へ。以降の編集は既存の `PlanActivitiesSection`
- 公開範囲は保存前に選べる。既定は非公開
- 会話と下書きは `sessionStorage` に置き、リロードしても続きから再開できる。保存するか「最初からやり直す」で消える
- AI が使えないとき（503）と上限に達したとき（429）はフォームへの導線を出す
- AI が書いた文章はテキストとして表示し、HTML としては解釈しない

## テスト

- ドメイン: `Normalize` / 検証の表形式テスト
- ユースケース: 偽の `PlanDraftGenerator` と偽のストアで Chat / Commit、回数上限
- リポジトリ: 標準ライブラリだけで作った偽の DB ドライバで、コミット・ロールバック・開始失敗を確認
- ハンドラ: ogen のサーバーを通して 200 / 201 / 400 / 401 / 429 / 503 / 500
- AI 実装: 実 API は叩かない。ローカルの偽サーバーに向けて、リクエストの中身と応答の変換を確認
- フロント: `npm test`（Vitest + jsdom + Testing Library）。API は axios のクライアントを差し替えて応答を決めていて、外には何も送らない
  - `lib/planDraft.test.ts`: 画面を使わないロジック
  - `components/PlanDraftPreview.test.tsx`: 下書きの表示、日ごとのまとまり、タイトルと開始日の編集
  - `pages/ChatPlanPage.test.tsx`: 送信（ボタン、Enter、Shift+Enter、日本語変換中の Enter、候補のボタン）、待ち中の表示、2 往復目に会話と下書きを送ること、失敗時の文言と入力の復元、保存（公開設定、手で直した値、保存できない条件、二重保存の防止、失敗時）、リロード後の再開、やり直し、AI の文章を HTML として扱わないこと
  - `App.test.tsx`: `/plans/new` がチャット、`/plans/new/manual` がフォーム、未ログインはログイン画面へ
- ミドルウェア: プランの取得とアクティビティ一覧で、トークンがあれば本人として、なければ匿名として扱い、期限切れや不正なトークンは 401 になることを確認

## 手で確かめたこと（2026-12-12）

`docker compose` の MySQL 8.0 に API をつなぎ、HTTP で通しで確認した。AI はローカルに立てた代役のサーバーに向けた（実際の AI は呼んでいない）。

- 登録、ログイン、チャット 2 往復、保存、保存したプランとアクティビティの読み出し、既存の編集 API での変更
- 保存時の行の中身: 日付は日数から計算、日ごとの並び順、絵文字、終了日の延長、公開範囲の既定値（非公開）
- 断るべき保存（開始日なしで予定あり、タイトルなし）は 400 になり、行が残らない
- AI が返した乱れた値（範囲外の日、不明なカテゴリ、読めない時刻、負の金額、大きすぎる金額）が正規化されて保存される
- 1 日の回数上限で 429、キーなしで 503、会話の形がおかしいと 400
- フロントは Vite の開発サーバーの `/api` プロキシ経由で、画面が使う `lib/planDraft.ts` の関数を使って同じ順序のリクエストを流した

この確認で、非公開プランを作成者本人が開けない不具合が見つかった。`getPlan` と `listPlanActivities` に `security` の指定がなく、トークンが読まれていなかった。チャットで作ったプランは既定で非公開なので、保存直後の画面が「見つかりません」になるところだった。両方を「トークンは任意」（`BearerAuth` または指定なし）にして直した。その結果、期限切れや不正なトークンを付けてこの 2 つを呼ぶと 401 になる。

マイグレーションは Atlas を使わず、SQL ファイルをそのまま流した。

## まだ確かめていないこと

- 実際の AI を呼んだときのプランの質、応答時間、費用
- 実際のブラウザでの見た目（レイアウト、色、スマホ幅）。操作はテストで確認しているが、テストの DOM はレイアウトを計算しない
- Atlas でのマイグレーション実行

## 確認中に見つけた、この機能とは別の点

- `GET /api/v1/plans` は `visibility=public` を付けないと 500 になる（画面は常に付けているので一覧は動く）。自分のプラン一覧を作るときに直す
- 登録の応答の `user.created_at` がゼロ値で返る
- 500 のときに内部のエラー文をそのまま返しているハンドラがある
- CORS の許可先が `localhost:5173` に固定

## 次にやること

1. 手元で API キーを設定して通しで動かし、プロンプトを調整する
2. 自分のプラン一覧（作ったプランに戻れるようにする）
3. 生成中の表示をストリーミングにする（いまは一括応答）

## 未決定

- AI の提供元・モデル・月の費用上限（有料。持ち主の判断）。いまの既定値は上の表のとおり
- 1 日の回数上限の値
