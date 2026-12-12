import { z } from "zod";
import type {
  PlanDraft,
  PlanDraftActivity,
  PlanDraftChatMessage,
} from "@/types/api";

// Logic of the chat based plan creation page that does not need React, kept
// here so it can be tested without a browser.

/** Limits of POST /plan-drafts/chat (see docs/api/openapi.yaml). */
export const CHAT_MAX_MESSAGES = 40;
export const CHAT_MAX_MESSAGE_LENGTH = 4000;

export const GREETING =
  "どんな旅行にしますか？行き先や日数、やりたいことをざっくり教えてください。たたき台を作ります。";

const DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/;

function parseDate(value: string | undefined): Date | undefined {
  if (!value || !DATE_PATTERN.test(value)) return undefined;
  const date = new Date(`${value}T00:00:00Z`);
  // Reject dates the calendar does not have, such as 2027-02-30.
  if (Number.isNaN(date.getTime()) || date.toISOString().slice(0, 10) !== value)
    return undefined;
  return date;
}

/** The calendar date ("YYYY-MM-DD") of a 1 based day of the trip. */
export function dayDate(
  startDate: string | undefined,
  day: number,
): string | undefined {
  const start = parseDate(startDate);
  if (!start || !Number.isInteger(day) || day < 1) return undefined;
  start.setUTCDate(start.getUTCDate() + day - 1);
  return start.toISOString().slice(0, 10);
}

const WEEKDAYS = ["日", "月", "火", "水", "木", "金", "土"];

/** "1月10日（日）" for "2027-01-10". */
export function formatDateLabel(value: string | undefined): string {
  const date = parseDate(value);
  if (!date) return "";
  return `${date.getUTCMonth() + 1}月${date.getUTCDate()}日（${WEEKDAYS[date.getUTCDay()]}）`;
}

export interface DraftDay {
  day: number;
  /** Set when the draft has a start date. */
  date?: string;
  activities: PlanDraftActivity[];
}

/** Activities grouped by day, in the order the draft lists them. */
export function groupActivitiesByDay(draft: PlanDraft): DraftDay[] {
  const days = new Map<number, PlanDraftActivity[]>();
  for (const activity of draft.activities) {
    const list = days.get(activity.day);
    if (list) list.push(activity);
    else days.set(activity.day, [activity]);
  }
  return [...days.entries()]
    .sort(([a], [b]) => a - b)
    .map(([day, activities]) => ({
      day,
      date: dayDate(draft.start_date, day),
      activities,
    }));
}

export function totalEstimatedCost(draft: PlanDraft): number {
  return draft.activities.reduce((sum, a) => sum + (a.estimated_cost ?? 0), 0);
}

export type SaveBlocker = "no-title" | "no-start-date";

/**
 * Why the draft cannot be saved yet, or undefined when it can. Activities are
 * stored with a calendar date, so a draft that has any needs a start date.
 */
export function saveBlocker(draft: PlanDraft): SaveBlocker | undefined {
  if (draft.title.trim() === "") return "no-title";
  if (draft.activities.length > 0 && !parseDate(draft.start_date))
    return "no-start-date";
  return undefined;
}

/**
 * The draft with a start date picked by hand. An end date that would now be
 * before the start is dropped; the server fills it in from the activities.
 */
export function withStartDate(draft: PlanDraft, startDate: string): PlanDraft {
  const next: PlanDraft = { ...draft, start_date: startDate || undefined };
  const start = parseDate(next.start_date);
  const end = parseDate(next.end_date);
  if (!start || (end && end < start)) next.end_date = undefined;
  return next;
}

/**
 * The part of the conversation to send: the newest messages that fit the
 * API limit, starting from a user message.
 */
export function historyForRequest(
  messages: PlanDraftChatMessage[],
): PlanDraftChatMessage[] {
  const recent = messages.slice(-CHAT_MAX_MESSAGES);
  const firstUser = recent.findIndex((m) => m.role === "user");
  return firstUser === -1 ? [] : recent.slice(firstUser);
}

export interface ChatFailure {
  text: string;
  /** True when retrying will not help and the form is the way forward. */
  offerManual: boolean;
}

/** What to tell the person when a chat request fails with this HTTP status. */
export function chatFailure(status: number | undefined): ChatFailure {
  switch (status) {
    case 503:
      return {
        text: "いまAIが使えません。フォームからプランを作成できます。",
        offerManual: true,
      };
    case 429:
      return {
        text: "今日のAIの利用回数が上限に達しました。続きは明日か、フォームから作成できます。",
        offerManual: true,
      };
    case 400:
      return {
        text: "メッセージを送信できませんでした。内容を短くしてもう一度お試しください。",
        offerManual: false,
      };
    default:
      return {
        text: "送信に失敗しました。もう一度お試しください。",
        offerManual: false,
      };
  }
}

// The conversation lives only in the browser until the plan is saved, so it
// is kept in sessionStorage to survive a reload.

const optionalText = z.string().optional();
const optionalAmount = z.number().int().nonnegative().optional();

const storedSessionSchema = z.object({
  messages: z.array(
    z.object({
      role: z.enum(["user", "assistant"]),
      content: z.string().min(1),
    }),
  ),
  draft: z
    .object({
      title: z.string(),
      description: optionalText,
      destination: optionalText,
      start_date: optionalText,
      end_date: optionalText,
      budget: optionalAmount,
      activities: z.array(
        z.object({
          day: z.number().int().min(1),
          start_time: optionalText,
          end_time: optionalText,
          title: z.string(),
          description: optionalText,
          location: optionalText,
          category: z.enum([
            "transport",
            "sightseeing",
            "meal",
            "accommodation",
            "activity",
            "shopping",
            "other",
          ]),
          estimated_cost: optionalAmount,
          memo: optionalText,
        }),
      ),
    })
    .optional(),
});

export interface StoredSession {
  messages: PlanDraftChatMessage[];
  draft?: PlanDraft;
}

/** Reads a stored session. Anything unreadable is treated as no session. */
export function parseStoredSession(
  raw: string | null,
): StoredSession | undefined {
  if (!raw) return undefined;
  try {
    const result = storedSessionSchema.safeParse(JSON.parse(raw));
    return result.success ? result.data : undefined;
  } catch {
    return undefined;
  }
}
