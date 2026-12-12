import { isAxiosError } from "axios";
import { Send } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { PlanDraftPreview } from "@/components/PlanDraftPreview";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useChatPlanDraft, useCommitPlanDraft } from "@/hooks/api";
import {
  CHAT_MAX_MESSAGE_LENGTH,
  type ChatFailure,
  chatFailure,
  GREETING,
  historyForRequest,
  parseStoredSession,
  saveBlocker,
} from "@/lib/planDraft";
import type { Plan, PlanDraft, PlanDraftChatMessage } from "@/types/api";

const MANUAL_PATH = "/plans/new/manual";
const STORAGE_KEY = "trip-planner:plan-draft-chat";

const SUGGESTIONS = [
  "週末に長野で温泉とそばを楽しみたい",
  "3月に2泊3日で金沢。食べ歩き中心で",
  "日帰りで鎌倉をのんびり散歩したい",
];

const saveBlockerText = {
  "no-title": "タイトルを入れると保存できます。",
  "no-start-date": "開始日を決めると保存できます。",
};

function loadSession() {
  try {
    return parseStoredSession(sessionStorage.getItem(STORAGE_KEY));
  } catch {
    // Storage can be unavailable (private mode, blocked cookies).
    return undefined;
  }
}

export function ChatPlanPage() {
  const navigate = useNavigate();
  const chat = useChatPlanDraft();
  const commit = useCommitPlanDraft();

  // Read storage once, not on every render.
  const [stored] = useState(loadSession);
  const [messages, setMessages] = useState<PlanDraftChatMessage[]>(
    stored?.messages ?? [],
  );
  const [draft, setDraft] = useState<PlanDraft | undefined>(stored?.draft);
  const [input, setInput] = useState("");
  const [failure, setFailure] = useState<ChatFailure>();
  const [visibility, setVisibility] = useState<Plan["visibility"]>("private");

  const logEndRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    try {
      if (messages.length === 0 && !draft) {
        sessionStorage.removeItem(STORAGE_KEY);
      } else {
        sessionStorage.setItem(
          STORAGE_KEY,
          JSON.stringify({ messages, draft }),
        );
      }
    } catch {
      // Without storage the conversation still works; it just will not
      // survive a reload.
    }
  }, [messages, draft]);

  const messageCount = messages.length;
  const waiting = chat.isPending;
  // biome-ignore lint/correctness/useExhaustiveDependencies: scroll whenever the log grows or the waiting bubble appears
  useEffect(() => {
    logEndRef.current?.scrollIntoView({ block: "nearest" });
  }, [messageCount, waiting]);

  const send = (text: string) => {
    const content = text.trim();
    if (!content || chat.isPending) return;

    const previous = messages;
    const next: PlanDraftChatMessage[] = [
      ...messages,
      { role: "user", content },
    ];
    setMessages(next);
    setInput("");
    setFailure(undefined);

    chat.mutate(
      { messages: historyForRequest(next), draft },
      {
        onSuccess: (res) => {
          setMessages([...next, { role: "assistant", content: res.reply }]);
          if (res.draft) setDraft(res.draft);
        },
        onError: (error) => {
          // Put the message back in the box so nothing typed is lost.
          setMessages(previous);
          setInput(content);
          setFailure(
            chatFailure(
              isAxiosError(error) ? error.response?.status : undefined,
            ),
          );
        },
      },
    );
  };

  const startOver = () => {
    setMessages([]);
    setDraft(undefined);
    setInput("");
    setFailure(undefined);
    commit.reset();
  };

  const save = async () => {
    if (!draft) return;
    try {
      const plan = await commit.mutateAsync({ draft, visibility });
      try {
        sessionStorage.removeItem(STORAGE_KEY);
      } catch {
        // Nothing to clean up when storage is unavailable.
      }
      navigate(`/plans/${plan.id}`);
    } catch {
      // The failure is shown from commit.isError below.
    }
  };

  const blocker = draft ? saveBlocker(draft) : undefined;
  const hasConversation = messages.length > 0 || draft !== undefined;

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h1 className="text-2xl font-bold">新しいプラン</h1>
        <div className="flex items-center gap-2">
          {hasConversation && (
            <Button variant="ghost" size="sm" onClick={startOver}>
              最初からやり直す
            </Button>
          )}
          <Button variant="outline" size="sm" asChild>
            <Link to={MANUAL_PATH}>フォームで作る</Link>
          </Button>
        </div>
      </div>

      <div className="grid gap-4 lg:grid-cols-2 lg:items-start">
        <Card>
          <CardHeader>
            <CardTitle className="text-lg">チャットで作る</CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <div
              role="log"
              aria-label="会話"
              className="space-y-3 max-h-[55vh] overflow-y-auto pr-1"
            >
              <ChatBubble speaker="assistant" content={GREETING} />
              {messages.map((m, index) => (
                <ChatBubble
                  // Messages are only ever appended, so the position is a stable key.
                  // biome-ignore lint/suspicious/noArrayIndexKey: see above
                  key={index}
                  speaker={m.role}
                  content={m.content}
                />
              ))}
              {chat.isPending && (
                <ChatBubble speaker="assistant" content="考え中です..." muted />
              )}
              <div ref={logEndRef} />
            </div>

            {messages.length === 0 && (
              <div className="flex flex-wrap gap-2">
                {SUGGESTIONS.map((s) => (
                  <Button
                    key={s}
                    variant="outline"
                    size="sm"
                    className="h-auto whitespace-normal py-1.5 text-left"
                    disabled={chat.isPending}
                    onClick={() => send(s)}
                  >
                    {s}
                  </Button>
                ))}
              </div>
            )}

            {failure && (
              <p role="alert" className="text-sm text-red-500">
                {failure.text}
                {failure.offerManual && (
                  <>
                    {" "}
                    <Link to={MANUAL_PATH} className="underline">
                      フォームで作る
                    </Link>
                  </>
                )}
              </p>
            )}

            <form
              className="flex items-end gap-2"
              onSubmit={(e) => {
                e.preventDefault();
                send(input);
              }}
            >
              <Label htmlFor="chat-input" className="sr-only">
                メッセージ
              </Label>
              <textarea
                id="chat-input"
                rows={2}
                value={input}
                maxLength={CHAT_MAX_MESSAGE_LENGTH}
                placeholder="例: 来月の連休に、車なしで行ける温泉"
                className="flex min-h-[60px] w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                onChange={(e) => setInput(e.target.value)}
                onKeyDown={(e) => {
                  // Enter sends, Shift+Enter breaks the line. While a Japanese
                  // conversion is open, Enter confirms the conversion instead.
                  if (
                    e.key === "Enter" &&
                    !e.shiftKey &&
                    !e.nativeEvent.isComposing
                  ) {
                    e.preventDefault();
                    send(input);
                  }
                }}
              />
              <Button
                type="submit"
                size="icon"
                aria-label="送信"
                disabled={chat.isPending || input.trim() === ""}
              >
                <Send className="h-4 w-4" aria-hidden="true" />
              </Button>
            </form>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-lg">プランの下書き</CardTitle>
          </CardHeader>
          <CardContent className="space-y-5">
            {draft ? (
              <>
                <PlanDraftPreview draft={draft} onChange={setDraft} />
                <div className="space-y-3 border-t pt-4">
                  <div className="space-y-1.5">
                    <Label htmlFor="draft-visibility">公開設定</Label>
                    <Select
                      value={visibility}
                      onValueChange={(v) =>
                        setVisibility(v as Plan["visibility"])
                      }
                    >
                      <SelectTrigger id="draft-visibility">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="private">非公開</SelectItem>
                        <SelectItem value="limited">限定公開</SelectItem>
                        <SelectItem value="public">公開</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                  {blocker && (
                    <p className="text-sm text-muted-foreground">
                      {saveBlockerText[blocker]}
                    </p>
                  )}
                  {commit.isError && (
                    <p role="alert" className="text-sm text-red-500">
                      プランの保存に失敗しました。もう一度お試しください。
                    </p>
                  )}
                  <Button
                    className="w-full"
                    disabled={
                      blocker !== undefined ||
                      commit.isPending ||
                      chat.isPending
                    }
                    onClick={save}
                  >
                    {commit.isPending ? "保存中..." : "このプランで保存"}
                  </Button>
                  <p className="text-xs text-muted-foreground">
                    保存したあとも、プランのページで行程を編集できます。
                  </p>
                </div>
              </>
            ) : (
              <p className="text-sm text-muted-foreground">
                チャットで話すと、ここにプランの下書きができていきます。保存するまではどこにも公開されません。
              </p>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

function ChatBubble({
  speaker,
  content,
  muted = false,
}: {
  speaker: PlanDraftChatMessage["role"];
  content: string;
  muted?: boolean;
}) {
  const mine = speaker === "user";
  return (
    <div className={mine ? "flex justify-end" : "flex justify-start"}>
      <p
        className={[
          "max-w-[85%] rounded-lg px-3 py-2 text-sm whitespace-pre-wrap break-words",
          mine ? "bg-primary text-primary-foreground" : "bg-muted",
          muted ? "text-muted-foreground" : "",
        ].join(" ")}
      >
        <span className="sr-only">{mine ? "あなた: " : "アシスタント: "}</span>
        {content}
      </p>
    </div>
  );
}
