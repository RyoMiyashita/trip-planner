import { fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { PlanDraft } from "@/types/api";
import { PlanDraftPreview } from "./PlanDraftPreview";

const nagano: PlanDraft = {
  title: "長野 温泉とそばの旅",
  description: "温泉とそばを楽しむ2日間",
  destination: "長野",
  start_date: "2027-01-10",
  end_date: "2027-01-11",
  budget: 60000,
  activities: [
    {
      day: 1,
      start_time: "10:00",
      end_time: "11:30",
      title: "善光寺参り",
      location: "善光寺",
      category: "sightseeing",
      estimated_cost: 600,
      description: "本堂と仲見世を歩く",
      memo: "御朱印帳を持っていく",
    },
    {
      day: 1,
      start_time: "12:00",
      title: "戸隠そば",
      category: "meal",
      estimated_cost: 1800,
    },
    { day: 2, title: "野沢温泉の外湯めぐり", category: "activity" },
  ],
};

describe("PlanDraftPreview", () => {
  it("shows the plan summary", () => {
    render(<PlanDraftPreview draft={nagano} onChange={() => {}} />);

    expect(screen.getByLabelText<HTMLInputElement>("タイトル").value).toBe(
      "長野 温泉とそばの旅",
    );
    expect(screen.getByLabelText<HTMLInputElement>("開始日").value).toBe(
      "2027-01-10",
    );
    expect(screen.getByText("温泉とそばを楽しむ2日間")).toBeTruthy();
    expect(screen.getByText("行き先").nextElementSibling?.textContent).toBe(
      "長野",
    );
    expect(screen.getByText("予算").nextElementSibling?.textContent).toBe(
      "¥60,000",
    );
    // 600 + 1800; the activity without a cost adds nothing.
    expect(screen.getByText("見積もり計").nextElementSibling?.textContent).toBe(
      "¥2,400",
    );
    expect(screen.getByText("終了日")).toBeTruthy();
  });

  it("groups the activities by day, with each day's date", () => {
    render(<PlanDraftPreview draft={nagano} onChange={() => {}} />);

    const headings = screen.getAllByRole("heading", { level: 3 });
    expect(headings).toHaveLength(2);
    expect(headings[0].textContent).toContain("1日目");
    expect(headings[1].textContent).toContain("2日目");
    // Day 2 is the day after the start date, so the two labels differ.
    const label = (h: HTMLElement) => h.textContent?.replace(/^\d+日目/, "");
    expect(label(headings[0])).not.toBe("");
    expect(label(headings[0])).not.toBe(label(headings[1]));

    const day1 = headings[0].closest("li");
    const day2 = headings[1].closest("li");
    if (!day1 || !day2) throw new Error("day sections not found");
    expect(within(day1).getByText("善光寺参り")).toBeTruthy();
    expect(within(day1).getByText("戸隠そば")).toBeTruthy();
    expect(within(day1).queryByText("野沢温泉の外湯めぐり")).toBeNull();
    expect(within(day2).getByText("野沢温泉の外湯めぐり")).toBeTruthy();
  });

  it("shows an activity's details", () => {
    render(<PlanDraftPreview draft={nagano} onChange={() => {}} />);

    const card = screen.getByText("善光寺参り").closest("li");
    if (!card) throw new Error("activity not found");
    const inCard = within(card);
    expect(inCard.getByText("観光")).toBeTruthy();
    expect(inCard.getByText("10:00 - 11:30")).toBeTruthy();
    expect(inCard.getByText("善光寺")).toBeTruthy();
    expect(inCard.getByText("¥600")).toBeTruthy();
    expect(inCard.getByText("本堂と仲見世を歩く")).toBeTruthy();
    expect(inCard.getByText("御朱印帳を持っていく")).toBeTruthy();

    // A start time alone is shown without a range.
    const soba = screen.getByText("戸隠そば").closest("li");
    if (!soba) throw new Error("activity not found");
    expect(within(soba).getByText("12:00")).toBeTruthy();
    expect(within(soba).getByText("食事")).toBeTruthy();
  });

  it("leaves out what the draft does not have", () => {
    render(
      <PlanDraftPreview
        draft={{ title: "まだ何もない旅", activities: [] }}
        onChange={() => {}}
      />,
    );

    expect(screen.getByText(/行程はまだありません/)).toBeTruthy();
    expect(screen.queryByText("行き先")).toBeNull();
    expect(screen.queryByText("終了日")).toBeNull();
    expect(screen.queryByText("予算")).toBeNull();
    expect(screen.queryByText("見積もり計")).toBeNull();
    expect(screen.queryByRole("heading", { level: 3 })).toBeNull();
    expect(screen.getByLabelText<HTMLInputElement>("開始日").value).toBe("");
  });

  it("shows days without dates when there is no start date", () => {
    render(
      <PlanDraftPreview
        draft={{ ...nagano, start_date: undefined, end_date: undefined }}
        onChange={() => {}}
      />,
    );

    const headings = screen.getAllByRole("heading", { level: 3 });
    expect(headings.map((h) => h.textContent)).toEqual(["1日目", "2日目"]);
  });

  it("reports a title edit", async () => {
    const onChange = vi.fn();
    render(<PlanDraftPreview draft={nagano} onChange={onChange} />);

    await userEvent.setup().type(screen.getByLabelText("タイトル"), "！");

    expect(onChange).toHaveBeenCalledTimes(1);
    expect(onChange).toHaveBeenCalledWith({
      ...nagano,
      title: "長野 温泉とそばの旅！",
    });
  });

  it("reports a start date picked by hand, keeping a later end date", () => {
    const onChange = vi.fn();
    render(<PlanDraftPreview draft={nagano} onChange={onChange} />);

    fireEvent.change(screen.getByLabelText("開始日"), {
      target: { value: "2027-01-09" },
    });

    expect(onChange).toHaveBeenCalledWith({
      ...nagano,
      start_date: "2027-01-09",
    });
  });

  it("drops an end date that would be before the new start date", () => {
    const onChange = vi.fn();
    render(<PlanDraftPreview draft={nagano} onChange={onChange} />);

    fireEvent.change(screen.getByLabelText("開始日"), {
      target: { value: "2027-02-01" },
    });

    expect(onChange).toHaveBeenCalledWith({
      ...nagano,
      start_date: "2027-02-01",
      end_date: undefined,
    });
  });

  it("shows text from the AI as text, not as HTML", () => {
    const { container } = render(
      <PlanDraftPreview
        draft={{
          title: "旅",
          description: '<img src="x" alt="injected">',
          activities: [
            { day: 1, title: "<b>太字</b>の予定", category: "other" },
          ],
        }}
        onChange={() => {}}
      />,
    );

    expect(container.querySelector("img")).toBeNull();
    expect(container.querySelector("b")).toBeNull();
    expect(screen.getByText("<b>太字</b>の予定")).toBeTruthy();
  });
});
