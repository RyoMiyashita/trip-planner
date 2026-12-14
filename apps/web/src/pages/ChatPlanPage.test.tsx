import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { AxiosError, type AxiosResponse } from "axios";
import { MemoryRouter, Route, Routes, useParams } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";
import api from "@/lib/axios";
import { GREETING } from "@/lib/planDraft";
import type { PlanDraft } from "@/types/api";
import { ChatPlanPage } from "./ChatPlanPage";

// The page talks to the API only through this client, so the tests answer
// its requests here. Nothing leaves the test process.
vi.mock("@/lib/axios", () => ({
  default: { post: vi.fn(), get: vi.fn() },
}));

const post = vi.mocked(api.post);

const STORAGE_KEY = "trip-planner:plan-draft-chat";
const FIRST_MESSAGE = "1月に長野で温泉とそばの旅がしたい";
const FIRST_REPLY = "2日間のたたき台を作りました。";

const nagano: PlanDraft = {
  title: "長野 温泉とそばの旅",
  destination: "長野",
  start_date: "2027-01-10",
  end_date: "2027-01-11",
  activities: [
    {
      day: 1,
      start_time: "10:00",
      title: "善光寺参り",
      category: "sightseeing",
    },
    { day: 2, title: "野沢温泉の外湯めぐり", category: "activity" },
  ],
};

function ok<T>(data: T) {
  return Promise.resolve({ data } as AxiosResponse<T>);
}

function httpError(status: number) {
  return new AxiosError(
    "request failed",
    "ERR_BAD_RESPONSE",
    undefined,
    undefined,
    {
      status,
    } as AxiosResponse,
  );
}

/** A promise the test settles by hand, to look at the page while it waits. */
function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

function PlanPageStub() {
  const { id } = useParams();
  return <p>プラン {id} のページ</p>;
}

function renderPage() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={["/plans/new"]}>
        <Routes>
          <Route path="/plans/new" element={<ChatPlanPage />} />
          <Route path="/plans/new/manual" element={<p>フォームのページ</p>} />
          <Route path="/plans/:id" element={<PlanPageStub />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
  return userEvent.setup();
}

const input = () => screen.getByLabelText<HTMLTextAreaElement>("メッセージ");
const sendButton = () =>
  screen.getByRole<HTMLButtonElement>("button", { name: "送信" });
const saveButton = () =>
  screen.getByRole<HTMLButtonElement>("button", { name: "このプランで保存" });

/** The chat log as text, one entry per bubble, speaker prefix included. */
function bubbles() {
  const log = screen.getByRole("log", { name: "会話" });
  return Array.from(log.querySelectorAll("p")).map((p) => p.textContent);
}

/** Sends the first message and waits for the reply with a draft. */
async function firstTurn(
  user: ReturnType<typeof userEvent.setup>,
  draft: PlanDraft | undefined = nagano,
) {
  post.mockReturnValueOnce(ok({ reply: FIRST_REPLY, draft }));
  await user.type(input(), FIRST_MESSAGE);
  await user.click(sendButton());
  await screen.findByText(FIRST_REPLY, { exact: false });
}

beforeEach(() => {
  post.mockReset();
});

describe("ChatPlanPage", () => {
  describe("before anything is said", () => {
    it("greets, offers suggestions and has nothing to save", () => {
      renderPage();

      expect(bubbles()).toEqual([`アシスタント: ${GREETING}`]);
      expect(
        screen.getByRole("button", {
          name: "週末に長野で温泉とそばを楽しみたい",
        }),
      ).toBeTruthy();
      expect(
        screen.getByText(/ここにプランの下書きができていきます/),
      ).toBeTruthy();
      expect(
        screen.queryByRole("button", { name: "このプランで保存" }),
      ).toBeNull();
      expect(
        screen.queryByRole("button", { name: "最初からやり直す" }),
      ).toBeNull();
      expect(sendButton().disabled).toBe(true);
    });

    it("does not send a message that is only spaces", async () => {
      const user = renderPage();

      await user.type(input(), "   ");
      expect(sendButton().disabled).toBe(true);
      await user.type(input(), "{Enter}");

      expect(post).not.toHaveBeenCalled();
    });

    it("links to the form", async () => {
      const user = renderPage();

      await user.click(screen.getByRole("link", { name: "フォームで作る" }));

      expect(screen.getByText("フォームのページ")).toBeTruthy();
    });
  });

  describe("sending a message", () => {
    it("shows the message, waits, then shows the reply and the draft", async () => {
      const user = renderPage();
      const reply = deferred<AxiosResponse>();
      post.mockReturnValueOnce(reply.promise);

      await user.type(input(), `  ${FIRST_MESSAGE}  `);
      await user.click(sendButton());

      // While waiting: the message is in the log, the box is empty and
      // nothing more can be sent.
      expect(bubbles()).toEqual([
        `アシスタント: ${GREETING}`,
        `あなた: ${FIRST_MESSAGE}`,
        "アシスタント: 考え中です...",
      ]);
      expect(input().value).toBe("");
      expect(sendButton().disabled).toBe(true);
      expect(
        screen.queryByRole("button", {
          name: "週末に長野で温泉とそばを楽しみたい",
        }),
      ).toBeNull();
      expect(post).toHaveBeenCalledTimes(1);
      expect(post).toHaveBeenCalledWith("/plan-drafts/chat", {
        messages: [{ role: "user", content: FIRST_MESSAGE }],
        draft: undefined,
      });

      reply.resolve({
        data: { reply: FIRST_REPLY, draft: nagano },
      } as AxiosResponse);

      await waitFor(() =>
        expect(bubbles()).toEqual([
          `アシスタント: ${GREETING}`,
          `あなた: ${FIRST_MESSAGE}`,
          `アシスタント: ${FIRST_REPLY}`,
        ]),
      );
      expect(screen.getByLabelText<HTMLInputElement>("タイトル").value).toBe(
        "長野 温泉とそばの旅",
      );
      expect(screen.getByText("善光寺参り")).toBeTruthy();
      expect(screen.getByText("野沢温泉の外湯めぐり")).toBeTruthy();
      expect(saveButton().disabled).toBe(false);
    });

    it("sends with Enter", async () => {
      const user = renderPage();
      post.mockReturnValueOnce(ok({ reply: FIRST_REPLY, draft: nagano }));

      await user.type(input(), `${FIRST_MESSAGE}{Enter}`);

      await screen.findByText(FIRST_REPLY, { exact: false });
      expect(post).toHaveBeenCalledTimes(1);
    });

    it("breaks the line with Shift+Enter instead of sending", async () => {
      const user = renderPage();

      await user.type(input(), "1行目{Shift>}{Enter}{/Shift}2行目");

      expect(post).not.toHaveBeenCalled();
      expect(input().value).toBe("1行目\n2行目");
    });

    it("does not send while a Japanese conversion is being confirmed", async () => {
      const user = renderPage();
      await user.type(input(), "ながの");

      fireEvent.keyDown(input(), { key: "Enter", isComposing: true });

      expect(post).not.toHaveBeenCalled();
      expect(input().value).toBe("ながの");
    });

    it("sends a suggestion when it is clicked", async () => {
      const user = renderPage();
      post.mockReturnValueOnce(ok({ reply: FIRST_REPLY, draft: nagano }));

      await user.click(
        screen.getByRole("button", {
          name: "日帰りで鎌倉をのんびり散歩したい",
        }),
      );

      await screen.findByText(FIRST_REPLY, { exact: false });
      expect(post).toHaveBeenCalledWith("/plan-drafts/chat", {
        messages: [
          { role: "user", content: "日帰りで鎌倉をのんびり散歩したい" },
        ],
        draft: undefined,
      });
    });

    it("sends the whole conversation and the current draft on the next turn", async () => {
      const user = renderPage();
      await firstTurn(user);
      // An edit made by hand has to reach the AI too.
      await user.type(screen.getByLabelText("タイトル"), "2027");
      post.mockReturnValueOnce(
        ok({ reply: "松本城を2日目に入れました。", draft: nagano }),
      );

      await user.type(input(), "2日目に松本城も入れて{Enter}");
      await screen.findByText("松本城を2日目に入れました。", { exact: false });

      expect(post).toHaveBeenLastCalledWith("/plan-drafts/chat", {
        messages: [
          { role: "user", content: FIRST_MESSAGE },
          { role: "assistant", content: FIRST_REPLY },
          { role: "user", content: "2日目に松本城も入れて" },
        ],
        draft: { ...nagano, title: "長野 温泉とそばの旅2027" },
      });
    });

    it("keeps the current draft when a reply comes without one", async () => {
      const user = renderPage();
      await firstTurn(user);
      post.mockReturnValueOnce(ok({ reply: "何人で行きますか？" }));

      await user.type(input(), "もう少し考えたい{Enter}");
      await screen.findByText("何人で行きますか？", { exact: false });

      expect(screen.getByText("善光寺参り")).toBeTruthy();
      expect(saveButton().disabled).toBe(false);
    });

    it("shows a reply from the AI as text, not as HTML", async () => {
      const user = renderPage();
      post.mockReturnValueOnce(
        ok({ reply: '<img src="x" alt="injected"><b>太字</b>' }),
      );

      await user.type(input(), `${FIRST_MESSAGE}{Enter}`);

      const log = screen.getByRole("log", { name: "会話" });
      await within(log).findByText('<img src="x" alt="injected"><b>太字</b>', {
        exact: false,
      });
      expect(log.querySelector("img")).toBeNull();
      expect(log.querySelector("b")).toBeNull();
    });
  });

  describe("when the chat request fails", () => {
    it.each([
      [503, "いまAIが使えません。フォームからプランを作成できます。", true],
      [
        429,
        "今日のAIの利用回数が上限に達しました。続きは明日か、フォームから作成できます。",
        true,
      ],
      [
        400,
        "メッセージを送信できませんでした。内容を短くしてもう一度お試しください。",
        false,
      ],
      [500, "送信に失敗しました。もう一度お試しください。", false],
    ])(
      "explains a %i and puts the message back in the box",
      async (status, text, offersForm) => {
        const user = renderPage();
        post.mockRejectedValueOnce(httpError(status));

        await user.type(input(), `${FIRST_MESSAGE}{Enter}`);

        const alert = await screen.findByRole("alert");
        expect(alert.textContent).toContain(text);
        expect(
          within(alert).queryByRole("link", { name: "フォームで作る" }) !==
            null,
        ).toBe(offersForm);
        // Nothing typed is lost, and the log is back to how it was.
        expect(input().value).toBe(FIRST_MESSAGE);
        expect(bubbles()).toEqual([`アシスタント: ${GREETING}`]);
      },
    );

    it("explains a failure with no response, such as being offline", async () => {
      const user = renderPage();
      post.mockRejectedValueOnce(new Error("Network Error"));

      await user.type(input(), `${FIRST_MESSAGE}{Enter}`);

      const alert = await screen.findByRole("alert");
      expect(alert.textContent).toBe(
        "送信に失敗しました。もう一度お試しください。",
      );
    });

    it("can be sent again, and the alert goes away", async () => {
      const user = renderPage();
      post.mockRejectedValueOnce(httpError(500));
      await user.type(input(), `${FIRST_MESSAGE}{Enter}`);
      await screen.findByRole("alert");
      post.mockReturnValueOnce(ok({ reply: FIRST_REPLY, draft: nagano }));

      await user.click(sendButton());

      await screen.findByText(FIRST_REPLY, { exact: false });
      expect(screen.queryByRole("alert")).toBeNull();
      expect(post).toHaveBeenLastCalledWith("/plan-drafts/chat", {
        messages: [{ role: "user", content: FIRST_MESSAGE }],
        draft: undefined,
      });
    });

    it("takes the form link in the alert to the form", async () => {
      const user = renderPage();
      post.mockRejectedValueOnce(httpError(503));
      await user.type(input(), `${FIRST_MESSAGE}{Enter}`);
      const alert = await screen.findByRole("alert");

      await user.click(
        within(alert).getByRole("link", { name: "フォームで作る" }),
      );

      expect(screen.getByText("フォームのページ")).toBeTruthy();
    });
  });

  describe("saving the draft", () => {
    it("saves as private by default and opens the new plan", async () => {
      const user = renderPage();
      await firstTurn(user);
      post.mockReturnValueOnce(ok({ plan: { id: 42 } }));

      await user.click(saveButton());

      await screen.findByText("プラン 42 のページ");
      expect(post).toHaveBeenLastCalledWith("/plan-drafts/commit", {
        draft: nagano,
        visibility: "private",
      });
      expect(sessionStorage.getItem(STORAGE_KEY)).toBeNull();
    });

    it("saves with the visibility that was picked", async () => {
      const user = renderPage();
      await firstTurn(user);
      post.mockReturnValueOnce(ok({ plan: { id: 7 } }));

      await user.click(screen.getByRole("combobox", { name: "公開設定" }));
      await user.click(await screen.findByRole("option", { name: "公開" }));
      await user.click(saveButton());

      await screen.findByText("プラン 7 のページ");
      expect(post).toHaveBeenLastCalledWith("/plan-drafts/commit", {
        draft: nagano,
        visibility: "public",
      });
    });

    it("saves the title and start date as edited by hand", async () => {
      const user = renderPage();
      await firstTurn(user);
      post.mockReturnValueOnce(ok({ plan: { id: 8 } }));

      const title = screen.getByLabelText("タイトル");
      await user.clear(title);
      await user.type(title, "冬の信州");
      fireEvent.change(screen.getByLabelText("開始日"), {
        target: { value: "2027-01-09" },
      });
      await user.click(saveButton());

      await screen.findByText("プラン 8 のページ");
      expect(post).toHaveBeenLastCalledWith("/plan-drafts/commit", {
        draft: { ...nagano, title: "冬の信州", start_date: "2027-01-09" },
        visibility: "private",
      });
    });

    it("asks for a start date before a draft with activities can be saved", async () => {
      const user = renderPage();
      await firstTurn(user, {
        ...nagano,
        start_date: undefined,
        end_date: undefined,
      });

      expect(saveButton().disabled).toBe(true);
      expect(screen.getByText("開始日を決めると保存できます。")).toBeTruthy();

      fireEvent.change(screen.getByLabelText("開始日"), {
        target: { value: "2027-01-10" },
      });

      expect(saveButton().disabled).toBe(false);
      expect(screen.queryByText("開始日を決めると保存できます。")).toBeNull();
    });

    it("asks for a title when it has been emptied", async () => {
      const user = renderPage();
      await firstTurn(user);

      await user.clear(screen.getByLabelText("タイトル"));

      expect(saveButton().disabled).toBe(true);
      expect(screen.getByText("タイトルを入れると保存できます。")).toBeTruthy();
    });

    it("stays on the page with the draft when saving fails", async () => {
      const user = renderPage();
      await firstTurn(user);
      post.mockRejectedValueOnce(httpError(500));

      await user.click(saveButton());

      const alert = await screen.findByRole("alert");
      expect(alert.textContent).toBe(
        "プランの保存に失敗しました。もう一度お試しください。",
      );
      expect(screen.getByText("善光寺参り")).toBeTruthy();
      expect(saveButton().disabled).toBe(false);
      expect(sessionStorage.getItem(STORAGE_KEY)).not.toBeNull();
    });

    it("cannot be saved twice while a save is running", async () => {
      const user = renderPage();
      await firstTurn(user);
      const saving = deferred<AxiosResponse>();
      post.mockReturnValueOnce(saving.promise);

      await user.click(saveButton());

      const busy = await screen.findByRole<HTMLButtonElement>("button", {
        name: "保存中...",
      });
      expect(busy.disabled).toBe(true);
      await user.click(busy);
      expect(
        post.mock.calls.filter(([url]) => url === "/plan-drafts/commit"),
      ).toHaveLength(1);

      saving.resolve({ data: { plan: { id: 9 } } } as AxiosResponse);
      await screen.findByText("プラン 9 のページ");
    });

    it("cannot be saved while the AI is still answering", async () => {
      const user = renderPage();
      await firstTurn(user);
      const reply = deferred<AxiosResponse>();
      post.mockReturnValueOnce(reply.promise);

      await user.type(input(), "2日目を変えて{Enter}");

      expect(saveButton().disabled).toBe(true);
      reply.resolve({
        data: { reply: "変えました。", draft: nagano },
      } as AxiosResponse);
      await screen.findByText("変えました。", { exact: false });
      expect(saveButton().disabled).toBe(false);
    });
  });

  describe("keeping the conversation across a reload", () => {
    it("stores the conversation and the draft after each turn", async () => {
      const user = renderPage();
      await firstTurn(user);

      await waitFor(() =>
        expect(
          JSON.parse(sessionStorage.getItem(STORAGE_KEY) ?? "null"),
        ).toEqual({
          messages: [
            { role: "user", content: FIRST_MESSAGE },
            { role: "assistant", content: FIRST_REPLY },
          ],
          draft: nagano,
        }),
      );
    });

    it("picks up a stored conversation", () => {
      sessionStorage.setItem(
        STORAGE_KEY,
        JSON.stringify({
          messages: [
            { role: "user", content: FIRST_MESSAGE },
            { role: "assistant", content: FIRST_REPLY },
          ],
          draft: nagano,
        }),
      );

      renderPage();

      expect(bubbles()).toEqual([
        `アシスタント: ${GREETING}`,
        `あなた: ${FIRST_MESSAGE}`,
        `アシスタント: ${FIRST_REPLY}`,
      ]);
      expect(screen.getByText("善光寺参り")).toBeTruthy();
      expect(saveButton().disabled).toBe(false);
      expect(post).not.toHaveBeenCalled();
    });

    it("starts fresh when what is stored cannot be read", () => {
      sessionStorage.setItem(STORAGE_KEY, "{not json");

      renderPage();

      expect(bubbles()).toEqual([`アシスタント: ${GREETING}`]);
      expect(
        screen.queryByRole("button", { name: "このプランで保存" }),
      ).toBeNull();
    });

    it("clears everything with 最初からやり直す", async () => {
      const user = renderPage();
      await firstTurn(user);

      await user.click(
        screen.getByRole("button", { name: "最初からやり直す" }),
      );

      expect(bubbles()).toEqual([`アシスタント: ${GREETING}`]);
      expect(screen.queryByText("善光寺参り")).toBeNull();
      expect(
        screen.queryByRole("button", { name: "このプランで保存" }),
      ).toBeNull();
      expect(
        screen.getByRole("button", {
          name: "週末に長野で温泉とそばを楽しみたい",
        }),
      ).toBeTruthy();
      await waitFor(() =>
        expect(sessionStorage.getItem(STORAGE_KEY)).toBeNull(),
      );
    });
  });
});
