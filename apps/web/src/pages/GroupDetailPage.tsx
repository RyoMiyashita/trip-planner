import { useState } from "react";
import { useParams } from "react-router-dom";
import { useAuth } from "@/hooks/useAuth";
import {
  useGroup,
  useInviteMember,
  useRemoveMember,
  useSchedule,
  useCreateScheduleItem,
  useDeleteScheduleItem,
} from "@/hooks/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Car, Home, Star, Utensils, Circle, Trash2, Plus } from "lucide-react";
import type { ScheduleItem } from "@/types/api";

const typeIcons: Record<ScheduleItem["type"], React.ElementType> = {
  transport: Car,
  accommodation: Home,
  activity: Star,
  meal: Utensils,
  other: Circle,
};

const typeLabels: Record<ScheduleItem["type"], string> = {
  transport: "移動",
  accommodation: "宿泊",
  activity: "アクティビティ",
  meal: "食事",
  other: "その他",
};

function formatDateTime(dateStr: string) {
  const d = new Date(dateStr);
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日 ${String(d.getHours()).padStart(2, "0")}:${String(d.getMinutes()).padStart(2, "0")}`;
}

export function GroupDetailPage() {
  const { id } = useParams<{ id: string }>();
  const groupId = Number(id);
  const { user } = useAuth();
  const { data: group, isLoading, isError } = useGroup(groupId);
  const inviteMember = useInviteMember(groupId);
  const removeMember = useRemoveMember(groupId);
  const { data: scheduleItems } = useSchedule(groupId);
  const createScheduleItem = useCreateScheduleItem(groupId);
  const deleteScheduleItem = useDeleteScheduleItem(groupId);

  const [inviteEmail, setInviteEmail] = useState("");
  const [showAddSchedule, setShowAddSchedule] = useState(false);
  const [newItem, setNewItem] = useState({
    title: "",
    type: "activity" as ScheduleItem["type"],
    start_time: "",
    end_time: "",
    location: "",
    description: "",
  });

  const isOwner = user && group && group.owner_id === user.id;

  const handleInvite = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!inviteEmail.trim()) return;
    await inviteMember.mutateAsync(inviteEmail.trim());
    setInviteEmail("");
  };

  const handleRemoveMember = async (userId: number) => {
    if (!confirm("このメンバーを削除しますか？")) return;
    await removeMember.mutateAsync(userId);
  };

  const handleAddScheduleItem = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newItem.title || !newItem.start_time) return;
    await createScheduleItem.mutateAsync({
      title: newItem.title,
      type: newItem.type,
      start_time: new Date(newItem.start_time).toISOString(),
      end_time: newItem.end_time
        ? new Date(newItem.end_time).toISOString()
        : undefined,
      location: newItem.location || undefined,
      description: newItem.description || undefined,
    });
    setNewItem({
      title: "",
      type: "activity",
      start_time: "",
      end_time: "",
      location: "",
      description: "",
    });
    setShowAddSchedule(false);
  };

  const handleDeleteScheduleItem = async (itemId: number) => {
    if (!confirm("このスケジュールを削除しますか？")) return;
    await deleteScheduleItem.mutateAsync(itemId);
  };

  if (isLoading) {
    return (
      <p className="text-center text-muted-foreground py-12">読み込み中...</p>
    );
  }

  if (isError || !group) {
    return (
      <p className="text-center text-red-500 py-12">
        グループが見つかりませんでした
      </p>
    );
  }

  const sortedSchedule = [...(scheduleItems ?? [])].sort(
    (a, b) =>
      new Date(a.start_time).getTime() - new Date(b.start_time).getTime(),
  );

  return (
    <div className="max-w-3xl mx-auto space-y-6">
      <div>
        <h1 className="text-2xl font-bold">{group.name}</h1>
        {group.description && (
          <p className="text-muted-foreground mt-1">{group.description}</p>
        )}
        {group.plan && (
          <p className="text-sm text-muted-foreground mt-1">
            📋 プラン: {group.plan.title}
          </p>
        )}
      </div>

      <Tabs defaultValue="members">
        <TabsList>
          <TabsTrigger value="members">メンバー</TabsTrigger>
          <TabsTrigger value="schedule">スケジュール</TabsTrigger>
        </TabsList>

        <TabsContent value="members" className="space-y-4 mt-4">
          <div className="space-y-2">
            {group.members?.map((member) => (
              <div
                key={member.user_id}
                className="flex items-center justify-between p-3 rounded-lg border"
              >
                <div className="flex items-center gap-3">
                  <Avatar className="h-8 w-8">
                    <AvatarFallback>{member.user.name[0]}</AvatarFallback>
                  </Avatar>
                  <div>
                    <span className="font-medium">{member.user.name}</span>
                    <Badge variant="outline" className="ml-2 text-xs">
                      {member.role === "owner" ? "オーナー" : "メンバー"}
                    </Badge>
                  </div>
                </div>
                {isOwner && member.user_id !== user?.id && (
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={() => handleRemoveMember(member.user_id)}
                    disabled={removeMember.isPending}
                  >
                    <Trash2 className="h-4 w-4" />
                  </Button>
                )}
              </div>
            ))}
          </div>

          {isOwner && (
            <Card>
              <CardHeader className="pb-2">
                <CardTitle className="text-base">メンバーを招待</CardTitle>
              </CardHeader>
              <CardContent>
                <form onSubmit={handleInvite} className="flex gap-2">
                  <Input
                    placeholder="メールアドレス"
                    type="email"
                    value={inviteEmail}
                    onChange={(e) => setInviteEmail(e.target.value)}
                    className="flex-1"
                  />
                  <Button type="submit" disabled={inviteMember.isPending}>
                    招待
                  </Button>
                </form>
                {inviteMember.isError && (
                  <p className="text-sm text-red-500 mt-2">
                    招待に失敗しました
                  </p>
                )}
              </CardContent>
            </Card>
          )}
        </TabsContent>

        <TabsContent value="schedule" className="space-y-4 mt-4">
          <div className="flex justify-end">
            <Button
              variant="outline"
              size="sm"
              onClick={() => setShowAddSchedule(!showAddSchedule)}
            >
              <Plus className="h-4 w-4 mr-1" />
              追加
            </Button>
          </div>

          {showAddSchedule && (
            <Card>
              <CardContent className="pt-4">
                <form onSubmit={handleAddScheduleItem} className="space-y-3">
                  <div className="space-y-1">
                    <Label htmlFor="sched-title">タイトル *</Label>
                    <Input
                      id="sched-title"
                      value={newItem.title}
                      onChange={(e) =>
                        setNewItem({ ...newItem, title: e.target.value })
                      }
                    />
                  </div>
                  <div className="space-y-1">
                    <Label>種類</Label>
                    <Select
                      value={newItem.type}
                      onValueChange={(v) =>
                        setNewItem({
                          ...newItem,
                          type: v as ScheduleItem["type"],
                        })
                      }
                    >
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {Object.entries(typeLabels).map(([value, label]) => (
                          <SelectItem key={value} value={value}>
                            {label}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                  <div className="grid grid-cols-2 gap-3">
                    <div className="space-y-1">
                      <Label htmlFor="sched-start">開始日時 *</Label>
                      <Input
                        id="sched-start"
                        type="datetime-local"
                        value={newItem.start_time}
                        onChange={(e) =>
                          setNewItem({ ...newItem, start_time: e.target.value })
                        }
                      />
                    </div>
                    <div className="space-y-1">
                      <Label htmlFor="sched-end">終了日時</Label>
                      <Input
                        id="sched-end"
                        type="datetime-local"
                        value={newItem.end_time}
                        onChange={(e) =>
                          setNewItem({ ...newItem, end_time: e.target.value })
                        }
                      />
                    </div>
                  </div>
                  <div className="space-y-1">
                    <Label htmlFor="sched-location">場所</Label>
                    <Input
                      id="sched-location"
                      value={newItem.location}
                      onChange={(e) =>
                        setNewItem({ ...newItem, location: e.target.value })
                      }
                    />
                  </div>
                  <div className="space-y-1">
                    <Label htmlFor="sched-desc">説明</Label>
                    <Input
                      id="sched-desc"
                      value={newItem.description}
                      onChange={(e) =>
                        setNewItem({ ...newItem, description: e.target.value })
                      }
                    />
                  </div>
                  <div className="flex gap-2">
                    <Button
                      type="submit"
                      disabled={createScheduleItem.isPending}
                    >
                      {createScheduleItem.isPending ? "追加中..." : "追加"}
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      onClick={() => setShowAddSchedule(false)}
                    >
                      キャンセル
                    </Button>
                  </div>
                </form>
              </CardContent>
            </Card>
          )}

          {sortedSchedule.length > 0 ? (
            <div className="relative space-y-0">
              {sortedSchedule.map((item, idx) => {
                const Icon = typeIcons[item.type] ?? Circle;
                const canDelete =
                  user && (item.created_by === user.id || isOwner);
                return (
                  <div key={item.id} className="flex gap-4">
                    <div className="flex flex-col items-center">
                      <div className="flex h-8 w-8 items-center justify-center rounded-full border bg-background">
                        <Icon className="h-4 w-4" />
                      </div>
                      {idx < sortedSchedule.length - 1 && (
                        <div className="w-px flex-1 bg-border" />
                      )}
                    </div>
                    <div className="flex-1 pb-6">
                      <div className="flex items-start justify-between">
                        <div>
                          <p className="font-medium">{item.title}</p>
                          <p className="text-xs text-muted-foreground">
                            {formatDateTime(item.start_time)}
                            {item.end_time &&
                              ` 〜 ${formatDateTime(item.end_time)}`}
                          </p>
                          {item.location && (
                            <p className="text-xs text-muted-foreground">
                              📍 {item.location}
                            </p>
                          )}
                          {item.description && (
                            <p className="text-sm mt-1">{item.description}</p>
                          )}
                        </div>
                        {canDelete && (
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => handleDeleteScheduleItem(item.id)}
                            disabled={deleteScheduleItem.isPending}
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        )}
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          ) : (
            <p className="text-center text-muted-foreground py-8">
              スケジュールはまだありません
            </p>
          )}
        </TabsContent>
      </Tabs>
    </div>
  );
}
