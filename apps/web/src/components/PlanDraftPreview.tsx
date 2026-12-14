import { Clock, MapPin, StickyNote } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  categoryColors,
  categoryIcons,
  categoryLabels,
} from "@/lib/activityCategory";
import {
  formatDateLabel,
  groupActivitiesByDay,
  totalEstimatedCost,
  withStartDate,
} from "@/lib/planDraft";
import type { PlanDraft, PlanDraftActivity } from "@/types/api";

function formatYen(amount: number) {
  return `¥${amount.toLocaleString()}`;
}

function formatTimeRange(activity: PlanDraftActivity) {
  if (!activity.start_time) return "";
  return activity.end_time
    ? `${activity.start_time} - ${activity.end_time}`
    : activity.start_time;
}

interface Props {
  draft: PlanDraft;
  /** Called when the title or the start date is edited by hand. */
  onChange: (draft: PlanDraft) => void;
}

/** The plan as it would be saved, with the title and start date editable. */
export function PlanDraftPreview({ draft, onChange }: Props) {
  const days = groupActivitiesByDay(draft);
  const total = totalEstimatedCost(draft);

  return (
    <div className="space-y-5">
      <div className="space-y-3">
        <div className="space-y-1.5">
          <Label htmlFor="draft-title">タイトル</Label>
          <Input
            id="draft-title"
            value={draft.title}
            maxLength={255}
            onChange={(e) => onChange({ ...draft, title: e.target.value })}
          />
        </div>
        <div className="grid grid-cols-2 gap-3">
          <div className="space-y-1.5">
            <Label htmlFor="draft-start-date">開始日</Label>
            <Input
              id="draft-start-date"
              type="date"
              value={draft.start_date ?? ""}
              onChange={(e) => onChange(withStartDate(draft, e.target.value))}
            />
          </div>
          <dl className="space-y-1 text-sm">
            {draft.destination && (
              <div className="flex gap-2">
                <dt className="text-muted-foreground shrink-0">行き先</dt>
                <dd>{draft.destination}</dd>
              </div>
            )}
            {draft.end_date && (
              <div className="flex gap-2">
                <dt className="text-muted-foreground shrink-0">終了日</dt>
                <dd>{formatDateLabel(draft.end_date)}</dd>
              </div>
            )}
            {draft.budget != null && (
              <div className="flex gap-2">
                <dt className="text-muted-foreground shrink-0">予算</dt>
                <dd>{formatYen(draft.budget)}</dd>
              </div>
            )}
            {total > 0 && (
              <div className="flex gap-2">
                <dt className="text-muted-foreground shrink-0">見積もり計</dt>
                <dd>{formatYen(total)}</dd>
              </div>
            )}
          </dl>
        </div>
        {draft.description && (
          <p className="text-sm text-muted-foreground whitespace-pre-wrap">
            {draft.description}
          </p>
        )}
      </div>

      {days.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          行程はまだありません。チャットで行きたい場所ややりたいことを伝えてください。
        </p>
      ) : (
        <ol className="space-y-5">
          {days.map(({ day, date, activities }) => (
            <li key={day} className="space-y-2">
              <h3 className="text-sm font-semibold">
                {day}日目
                {date && (
                  <span className="ml-2 font-normal text-muted-foreground">
                    {formatDateLabel(date)}
                  </span>
                )}
              </h3>
              <ul className="space-y-2">
                {activities.map((activity, index) => {
                  const Icon = categoryIcons[activity.category];
                  const time = formatTimeRange(activity);
                  return (
                    <li
                      // A draft activity has no id; its position within the
                      // day is stable between renders of the same draft.
                      // biome-ignore lint/suspicious/noArrayIndexKey: see above
                      key={index}
                      className="rounded-md border p-3 space-y-1.5"
                    >
                      <div className="flex flex-wrap items-center gap-2">
                        <Badge
                          variant="outline"
                          className={categoryColors[activity.category]}
                        >
                          <Icon className="h-3 w-3 mr-1" aria-hidden="true" />
                          {categoryLabels[activity.category]}
                        </Badge>
                        <span className="font-medium text-sm">
                          {activity.title}
                        </span>
                      </div>
                      <div className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
                        {time && (
                          <span className="inline-flex items-center gap-1">
                            <Clock className="h-3 w-3" aria-hidden="true" />
                            {time}
                          </span>
                        )}
                        {activity.location && (
                          <span className="inline-flex items-center gap-1">
                            <MapPin className="h-3 w-3" aria-hidden="true" />
                            {activity.location}
                          </span>
                        )}
                        {activity.estimated_cost != null && (
                          <span>{formatYen(activity.estimated_cost)}</span>
                        )}
                      </div>
                      {activity.description && (
                        <p className="text-sm whitespace-pre-wrap">
                          {activity.description}
                        </p>
                      )}
                      {activity.memo && (
                        <p className="inline-flex items-start gap-1 text-xs text-muted-foreground whitespace-pre-wrap">
                          <StickyNote
                            className="h-3 w-3 mt-0.5 shrink-0"
                            aria-hidden="true"
                          />
                          {activity.memo}
                        </p>
                      )}
                    </li>
                  );
                })}
              </ul>
            </li>
          ))}
        </ol>
      )}
    </div>
  );
}
