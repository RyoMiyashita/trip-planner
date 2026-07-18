import { useState } from "react";
import {
  usePlanActivities,
  useCreatePlanActivity,
  useUpdatePlanActivity,
  useDeletePlanActivity,
} from "@/hooks/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import {
  Car,
  Eye,
  Utensils,
  Home,
  Star,
  ShoppingBag,
  Circle,
  Plus,
  Trash2,
  Pencil,
  Clock,
  MapPin,
  StickyNote,
} from "lucide-react";
import type { PlanActivity } from "@/types/api";

type ActivityCategory = PlanActivity["category"];

const categoryIcons: Record<ActivityCategory, React.ElementType> = {
  transport: Car,
  sightseeing: Eye,
  meal: Utensils,
  accommodation: Home,
  activity: Star,
  shopping: ShoppingBag,
  other: Circle,
};

const categoryLabels: Record<ActivityCategory, string> = {
  transport: "移動",
  sightseeing: "観光",
  meal: "食事",
  accommodation: "宿泊",
  activity: "アクティビティ",
  shopping: "買い物",
  other: "その他",
};

const categoryColors: Record<ActivityCategory, string> = {
  transport: "bg-blue-100 text-blue-700 border-blue-200",
  sightseeing: "bg-amber-100 text-amber-700 border-amber-200",
  meal: "bg-orange-100 text-orange-700 border-orange-200",
  accommodation: "bg-purple-100 text-purple-700 border-purple-200",
  activity: "bg-green-100 text-green-700 border-green-200",
  shopping: "bg-pink-100 text-pink-700 border-pink-200",
  other: "bg-gray-100 text-gray-700 border-gray-200",
};

interface ActivityFormData {
  date: string;
  start_time: string;
  end_time: string;
  title: string;
  description: string;
  location: string;
  category: ActivityCategory;
  sort_order: number;
  estimated_cost: string;
  memo: string;
}

const emptyForm: ActivityFormData = {
  date: "",
  start_time: "",
  end_time: "",
  title: "",
  description: "",
  location: "",
  category: "activity",
  sort_order: 0,
  estimated_cost: "",
  memo: "",
};

function formatDateLabel(dateStr: string) {
  const d = new Date(`${dateStr}T00:00:00`);
  const weekdays = ["日", "月", "火", "水", "木", "金", "土"];
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日（${weekdays[d.getDay()]}）`;
}

function formatTime(time?: string) {
  if (!time) return "";
  return time.slice(0, 5);
}

function formatCost(cost?: number) {
  if (cost == null) return "";
  return `¥${cost.toLocaleString()}`;
}

interface Props {
  planId: number;
  isOwner: boolean;
  startDate?: string;
  endDate?: string;
}

export function PlanActivitiesSection({
  planId,
  isOwner,
  startDate,
  endDate,
}: Props) {
  const { data: activities, isLoading } = usePlanActivities(planId);
  const createActivity = useCreatePlanActivity(planId);
  const updateActivity = useUpdatePlanActivity(planId);
  const deleteActivity = useDeletePlanActivity(planId);

  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingActivity, setEditingActivity] = useState<PlanActivity | null>(
    null,
  );
  const [form, setForm] = useState<ActivityFormData>(emptyForm);

  const openCreateDialog = (date?: string) => {
    setEditingActivity(null);
    setForm({
      ...emptyForm,
      date: date || startDate || "",
      sort_order: activities
        ? activities.filter((a) => a.date === (date || startDate)).length
        : 0,
    });
    setDialogOpen(true);
  };

  const openEditDialog = (activity: PlanActivity) => {
    setEditingActivity(activity);
    setForm({
      date: activity.date,
      start_time: activity.start_time || "",
      end_time: activity.end_time || "",
      title: activity.title,
      description: activity.description || "",
      location: activity.location || "",
      category: activity.category,
      sort_order: activity.sort_order,
      estimated_cost:
        activity.estimated_cost != null ? String(activity.estimated_cost) : "",
      memo: activity.memo || "",
    });
    setDialogOpen(true);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.title || !form.date) return;

    const payload = {
      date: form.date,
      title: form.title,
      category: form.category,
      sort_order: form.sort_order,
      start_time: form.start_time || undefined,
      end_time: form.end_time || undefined,
      description: form.description || undefined,
      location: form.location || undefined,
      estimated_cost: form.estimated_cost
        ? Number(form.estimated_cost)
        : undefined,
      memo: form.memo || undefined,
    };

    if (editingActivity) {
      await updateActivity.mutateAsync({
        activityId: editingActivity.id,
        data: payload,
      });
    } else {
      await createActivity.mutateAsync(payload);
    }
    setDialogOpen(false);
  };

  const handleDelete = async (activityId: number) => {
    if (!confirm("このアクティビティを削除しますか？")) return;
    await deleteActivity.mutateAsync(activityId);
  };

  // Group activities by date
  const grouped = (activities ?? []).reduce<Record<string, PlanActivity[]>>(
    (acc, activity) => {
      const key = activity.date;
      if (!acc[key]) acc[key] = [];
      acc[key].push(activity);
      return acc;
    },
    {},
  );

  // Generate date list: if plan has date range, use it; otherwise use activity dates
  let dateKeys: string[];
  if (startDate && endDate) {
    dateKeys = [];
    const current = new Date(`${startDate}T00:00:00`);
    const end = new Date(`${endDate}T00:00:00`);
    while (current <= end) {
      dateKeys.push(current.toISOString().split("T")[0]);
      current.setDate(current.getDate() + 1);
    }
    // Also include any activity dates outside the range
    for (const key of Object.keys(grouped)) {
      if (!dateKeys.includes(key)) dateKeys.push(key);
    }
  } else {
    dateKeys = Object.keys(grouped);
  }
  dateKeys.sort();

  if (isLoading) {
    return (
      <p className="text-center text-muted-foreground py-8">読み込み中...</p>
    );
  }

  const isPending =
    createActivity.isPending ||
    updateActivity.isPending ||
    deleteActivity.isPending;

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold">旅のしおり</h2>
        {isOwner && (
          <Button
            variant="outline"
            size="sm"
            onClick={() => openCreateDialog()}
          >
            <Plus className="h-4 w-4 mr-1" />
            追加
          </Button>
        )}
      </div>

      {dateKeys.length === 0 && (activities ?? []).length === 0 ? (
        <Card>
          <CardContent className="py-8">
            <p className="text-center text-muted-foreground">
              アクティビティはまだありません
            </p>
            {isOwner && (
              <p className="text-center text-sm text-muted-foreground mt-2">
                「追加」ボタンからアクティビティを追加しましょう
              </p>
            )}
          </CardContent>
        </Card>
      ) : (
        dateKeys.map((date, dateIdx) => {
          const dayActivities = grouped[date] ?? [];
          const dayNumber = dateIdx + 1;
          const totalCost = dayActivities.reduce(
            (sum, a) => sum + (a.estimated_cost ?? 0),
            0,
          );

          return (
            <div key={date} className="space-y-3">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2">
                  <Badge variant="secondary" className="text-xs">
                    Day {dayNumber}
                  </Badge>
                  <h3 className="font-medium text-sm">
                    {formatDateLabel(date)}
                  </h3>
                  {totalCost > 0 && (
                    <span className="text-xs text-muted-foreground">
                      (合計 {formatCost(totalCost)})
                    </span>
                  )}
                </div>
                {isOwner && (
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => openCreateDialog(date)}
                  >
                    <Plus className="h-3.5 w-3.5" />
                  </Button>
                )}
              </div>

              {dayActivities.length > 0 ? (
                <div className="relative space-y-0 ml-2">
                  {dayActivities.map((activity, idx) => {
                    const Icon = categoryIcons[activity.category] ?? Circle;
                    const colorClass =
                      categoryColors[activity.category] ?? categoryColors.other;

                    return (
                      <div key={activity.id} className="flex gap-3">
                        {/* Timeline */}
                        <div className="flex flex-col items-center">
                          <div
                            className={`flex h-8 w-8 items-center justify-center rounded-full border ${colorClass}`}
                          >
                            <Icon className="h-4 w-4" />
                          </div>
                          {idx < dayActivities.length - 1 && (
                            <div className="w-px flex-1 bg-border" />
                          )}
                        </div>

                        {/* Content */}
                        <div className="flex-1 pb-4">
                          <div className="flex items-start justify-between gap-2">
                            <div className="min-w-0 flex-1">
                              <div className="flex items-center gap-2 flex-wrap">
                                <p className="font-medium">{activity.title}</p>
                                <Badge variant="outline" className="text-xs">
                                  {categoryLabels[activity.category]}
                                </Badge>
                              </div>

                              {(activity.start_time || activity.end_time) && (
                                <p className="text-xs text-muted-foreground flex items-center gap-1 mt-0.5">
                                  <Clock className="h-3 w-3" />
                                  {formatTime(activity.start_time)}
                                  {activity.end_time &&
                                    ` - ${formatTime(activity.end_time)}`}
                                </p>
                              )}

                              {activity.location && (
                                <p className="text-xs text-muted-foreground flex items-center gap-1 mt-0.5">
                                  <MapPin className="h-3 w-3" />
                                  {activity.location}
                                </p>
                              )}

                              {activity.description && (
                                <p className="text-sm mt-1 text-muted-foreground">
                                  {activity.description}
                                </p>
                              )}

                              {activity.memo && (
                                <p className="text-xs text-muted-foreground flex items-center gap-1 mt-1">
                                  <StickyNote className="h-3 w-3" />
                                  {activity.memo}
                                </p>
                              )}

                              {activity.estimated_cost != null && (
                                <p className="text-xs text-muted-foreground mt-0.5">
                                  {formatCost(activity.estimated_cost)}
                                </p>
                              )}
                            </div>

                            {isOwner && (
                              <div className="flex gap-1 shrink-0">
                                <Button
                                  variant="ghost"
                                  size="sm"
                                  onClick={() => openEditDialog(activity)}
                                >
                                  <Pencil className="h-3.5 w-3.5" />
                                </Button>
                                <Button
                                  variant="ghost"
                                  size="sm"
                                  onClick={() => handleDelete(activity.id)}
                                  disabled={deleteActivity.isPending}
                                >
                                  <Trash2 className="h-3.5 w-3.5" />
                                </Button>
                              </div>
                            )}
                          </div>
                        </div>
                      </div>
                    );
                  })}
                </div>
              ) : (
                <p className="text-sm text-muted-foreground ml-2 py-2">
                  この日の予定はまだありません
                </p>
              )}
            </div>
          );
        })
      )}

      {/* Create / Edit Dialog */}
      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent className="max-h-[90vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>
              {editingActivity
                ? "アクティビティを編集"
                : "アクティビティを追加"}
            </DialogTitle>
            <DialogDescription>
              {editingActivity
                ? "アクティビティの内容を編集します"
                : "旅のしおりにアクティビティを追加します"}
            </DialogDescription>
          </DialogHeader>

          <form onSubmit={handleSubmit} className="space-y-3">
            <div className="space-y-1">
              <Label htmlFor="act-title">タイトル *</Label>
              <Input
                id="act-title"
                value={form.title}
                onChange={(e) => setForm({ ...form, title: e.target.value })}
                placeholder="例: 東京タワー見学"
              />
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1">
                <Label htmlFor="act-date">日付 *</Label>
                <Input
                  id="act-date"
                  type="date"
                  value={form.date}
                  onChange={(e) => setForm({ ...form, date: e.target.value })}
                />
              </div>
              <div className="space-y-1">
                <Label>カテゴリ</Label>
                <Select
                  value={form.category}
                  onValueChange={(v) =>
                    setForm({
                      ...form,
                      category: v as ActivityCategory,
                    })
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {Object.entries(categoryLabels).map(([value, label]) => (
                      <SelectItem key={value} value={value}>
                        {label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1">
                <Label htmlFor="act-start">開始時刻</Label>
                <Input
                  id="act-start"
                  type="time"
                  value={form.start_time}
                  onChange={(e) =>
                    setForm({ ...form, start_time: e.target.value })
                  }
                />
              </div>
              <div className="space-y-1">
                <Label htmlFor="act-end">終了時刻</Label>
                <Input
                  id="act-end"
                  type="time"
                  value={form.end_time}
                  onChange={(e) =>
                    setForm({ ...form, end_time: e.target.value })
                  }
                />
              </div>
            </div>

            <div className="space-y-1">
              <Label htmlFor="act-location">場所</Label>
              <Input
                id="act-location"
                value={form.location}
                onChange={(e) => setForm({ ...form, location: e.target.value })}
                placeholder="例: 東京都港区芝公園"
              />
            </div>

            <div className="space-y-1">
              <Label htmlFor="act-desc">説明</Label>
              <Input
                id="act-desc"
                value={form.description}
                onChange={(e) =>
                  setForm({ ...form, description: e.target.value })
                }
              />
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1">
                <Label htmlFor="act-cost">見積もりコスト (円)</Label>
                <Input
                  id="act-cost"
                  type="number"
                  value={form.estimated_cost}
                  onChange={(e) =>
                    setForm({
                      ...form,
                      estimated_cost: e.target.value,
                    })
                  }
                  placeholder="0"
                />
              </div>
              <div className="space-y-1">
                <Label htmlFor="act-order">並び順</Label>
                <Input
                  id="act-order"
                  type="number"
                  value={form.sort_order}
                  onChange={(e) =>
                    setForm({
                      ...form,
                      sort_order: Number(e.target.value),
                    })
                  }
                />
              </div>
            </div>

            <div className="space-y-1">
              <Label htmlFor="act-memo">メモ</Label>
              <Input
                id="act-memo"
                value={form.memo}
                onChange={(e) => setForm({ ...form, memo: e.target.value })}
                placeholder="予約番号、持ち物など"
              />
            </div>

            <div className="flex gap-2 pt-2">
              <Button type="submit" disabled={isPending}>
                {isPending ? "保存中..." : editingActivity ? "更新" : "追加"}
              </Button>
              <Button
                type="button"
                variant="ghost"
                onClick={() => setDialogOpen(false)}
              >
                キャンセル
              </Button>
            </div>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  );
}
