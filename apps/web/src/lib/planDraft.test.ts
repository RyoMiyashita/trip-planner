import assert from "node:assert/strict";
import { describe, it } from "vitest";
import type { PlanDraft, PlanDraftChatMessage } from "../types/api.ts";
import {
  CHAT_MAX_MESSAGES,
  chatFailure,
  dayDate,
  formatDateLabel,
  groupActivitiesByDay,
  historyForRequest,
  parseStoredSession,
  saveBlocker,
  totalEstimatedCost,
  withStartDate,
} from "./planDraft.ts";

// Run with `npm test`. These need no DOM; the screen tests are next to the
// components.

function draft(overrides: Partial<PlanDraft> = {}): PlanDraft {
  return { title: "長野の旅", activities: [], ...overrides };
}

function activity(day: number, title: string, estimated_cost?: number) {
  return { day, title, category: "activity" as const, estimated_cost };
}

describe("dayDate", () => {
  it("returns the start date for day 1", () => {
    assert.equal(dayDate("2027-01-10", 1), "2027-01-10");
  });

  it("crosses month and year ends", () => {
    assert.equal(dayDate("2026-12-31", 2), "2027-01-01");
    assert.equal(dayDate("2028-02-28", 2), "2028-02-29");
    assert.equal(dayDate("2027-02-28", 2), "2027-03-01");
  });

  it("is undefined without a usable start date or day", () => {
    assert.equal(dayDate(undefined, 1), undefined);
    assert.equal(dayDate("", 1), undefined);
    assert.equal(dayDate("2027-02-30", 1), undefined);
    assert.equal(dayDate("2027/01/10", 1), undefined);
    assert.equal(dayDate("2027-01-10", 0), undefined);
    assert.equal(dayDate("2027-01-10", 1.5), undefined);
  });
});

describe("formatDateLabel", () => {
  it("shows month, day and weekday", () => {
    assert.equal(formatDateLabel("2027-01-10"), "1月10日（日）");
    assert.equal(formatDateLabel("2026-12-12"), "12月12日（土）");
  });

  it("is empty for a missing or invalid date", () => {
    assert.equal(formatDateLabel(undefined), "");
    assert.equal(formatDateLabel("someday"), "");
  });
});

describe("groupActivitiesByDay", () => {
  it("groups by day in day order and keeps the order within a day", () => {
    const days = groupActivitiesByDay(
      draft({
        start_date: "2027-01-10",
        activities: [
          activity(2, "善光寺"),
          activity(1, "新幹線"),
          activity(1, "そば"),
        ],
      }),
    );
    assert.deepEqual(
      days.map((d) => [d.day, d.date, d.activities.map((a) => a.title)]),
      [
        [1, "2027-01-10", ["新幹線", "そば"]],
        [2, "2027-01-11", ["善光寺"]],
      ],
    );
  });

  it("leaves dates out when the start date is undecided", () => {
    const days = groupActivitiesByDay(
      draft({ activities: [activity(1, "散歩")] }),
    );
    assert.equal(days[0].date, undefined);
  });

  it("is empty for a draft without activities", () => {
    assert.deepEqual(groupActivitiesByDay(draft()), []);
  });
});

describe("totalEstimatedCost", () => {
  it("adds the costs that are set", () => {
    const total = totalEstimatedCost(
      draft({
        activities: [
          activity(1, "a", 8000),
          activity(1, "b"),
          activity(2, "c", 500),
        ],
      }),
    );
    assert.equal(total, 8500);
  });
});

describe("saveBlocker", () => {
  it("allows a titled draft without activities and without dates", () => {
    assert.equal(saveBlocker(draft()), undefined);
  });

  it("needs a title", () => {
    assert.equal(saveBlocker(draft({ title: "  " })), "no-title");
  });

  it("needs a start date once there are activities", () => {
    const activities = [activity(1, "散歩")];
    assert.equal(saveBlocker(draft({ activities })), "no-start-date");
    assert.equal(
      saveBlocker(draft({ activities, start_date: "2027-02-30" })),
      "no-start-date",
    );
    assert.equal(
      saveBlocker(draft({ activities, start_date: "2027-01-10" })),
      undefined,
    );
  });
});

describe("withStartDate", () => {
  it("sets the start date and keeps a later end date", () => {
    const next = withStartDate(
      draft({ start_date: "2027-01-10", end_date: "2027-01-12" }),
      "2027-01-11",
    );
    assert.equal(next.start_date, "2027-01-11");
    assert.equal(next.end_date, "2027-01-12");
  });

  it("drops an end date that would be before the start", () => {
    const next = withStartDate(draft({ end_date: "2027-01-12" }), "2027-02-01");
    assert.equal(next.end_date, undefined);
  });

  it("clears both dates when the start date is cleared", () => {
    const next = withStartDate(
      draft({ start_date: "2027-01-10", end_date: "2027-01-12" }),
      "",
    );
    assert.equal(next.start_date, undefined);
    assert.equal(next.end_date, undefined);
  });

  it("does not change the draft it was given", () => {
    const original = draft({ start_date: "2027-01-10" });
    withStartDate(original, "2027-03-01");
    assert.equal(original.start_date, "2027-01-10");
  });
});

describe("historyForRequest", () => {
  const user = (content: string): PlanDraftChatMessage => ({
    role: "user",
    content,
  });
  const assistant = (content: string): PlanDraftChatMessage => ({
    role: "assistant",
    content,
  });

  it("sends a short conversation as it is", () => {
    const messages = [user("a"), assistant("b"), user("c")];
    assert.deepEqual(historyForRequest(messages), messages);
  });

  it("keeps the newest messages within the limit, starting from the user", () => {
    const messages: PlanDraftChatMessage[] = [];
    for (let i = 0; i < 30; i++) {
      messages.push(user(`u${i}`), assistant(`a${i}`));
    }
    messages.push(user("latest"));

    const sent = historyForRequest(messages);
    assert.ok(sent.length <= CHAT_MAX_MESSAGES);
    assert.equal(sent[0].role, "user");
    assert.equal(sent.at(-1)?.content, "latest");
    // 61 messages: the newest 40 start with an assistant message, which is dropped.
    assert.equal(sent.length, CHAT_MAX_MESSAGES - 1);
  });

  it("is empty when there is no user message", () => {
    assert.deepEqual(historyForRequest([assistant("hi")]), []);
    assert.deepEqual(historyForRequest([]), []);
  });
});

describe("chatFailure", () => {
  it("offers the form when retrying cannot help", () => {
    assert.equal(chatFailure(503).offerManual, true);
    assert.equal(chatFailure(429).offerManual, true);
  });

  it("asks to retry otherwise", () => {
    assert.equal(chatFailure(500).offerManual, false);
    assert.equal(chatFailure(400).offerManual, false);
    assert.equal(chatFailure(undefined).offerManual, false);
  });

  it("gives each known status its own text", () => {
    const texts = [503, 429, 400, 500].map((s) => chatFailure(s).text);
    assert.equal(new Set(texts).size, texts.length);
  });
});

describe("parseStoredSession", () => {
  const session = {
    messages: [
      { role: "user", content: "長野" },
      { role: "assistant", content: "いいですね" },
    ],
    draft: {
      title: "長野の旅",
      start_date: "2027-01-10",
      activities: [
        { day: 1, title: "そば", category: "meal", estimated_cost: 1200 },
      ],
    },
  };

  it("reads back what was stored", () => {
    assert.deepEqual(parseStoredSession(JSON.stringify(session)), session);
  });

  it("reads a session that has no draft yet", () => {
    const stored = { messages: session.messages };
    assert.deepEqual(parseStoredSession(JSON.stringify(stored)), stored);
  });

  it("treats anything unreadable as no session", () => {
    const broken = [
      null,
      "",
      "not json",
      "[]",
      JSON.stringify({ messages: "x" }),
      JSON.stringify({ messages: [{ role: "system", content: "x" }] }),
      JSON.stringify({ messages: [{ role: "user", content: "" }] }),
      JSON.stringify({ ...session, draft: { title: "t" } }),
      JSON.stringify({
        ...session,
        draft: {
          title: "t",
          activities: [{ day: 0, title: "x", category: "meal" }],
        },
      }),
      JSON.stringify({
        ...session,
        draft: {
          title: "t",
          activities: [{ day: 1, title: "x", category: "nap" }],
        },
      }),
    ];
    for (const raw of broken) {
      assert.equal(parseStoredSession(raw), undefined, `input: ${raw}`);
    }
  });
});
