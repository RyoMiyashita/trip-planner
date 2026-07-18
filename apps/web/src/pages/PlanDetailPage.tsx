import { useParams, useNavigate, Link } from "react-router-dom";
import { useAuth } from "@/hooks/useAuth";
import { usePlan, useDeletePlan, useClonePlan } from "@/hooks/api";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { PlanActivitiesSection } from "@/components/PlanActivitiesSection";

function formatDate(dateStr?: string) {
  if (!dateStr) return "";
  const d = new Date(dateStr);
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日`;
}

function formatBudget(budget?: number) {
  if (budget == null) return "";
  return `¥${budget.toLocaleString()}`;
}

export function PlanDetailPage() {
  const { id } = useParams<{ id: string }>();
  const planId = Number(id);
  const navigate = useNavigate();
  const { user, isAuthenticated } = useAuth();
  const { data: plan, isLoading, isError } = usePlan(planId);
  const deletePlan = useDeletePlan();
  const clonePlan = useClonePlan();

  const isOwner = user && plan && user.id === plan.owner_id;

  const handleDelete = async () => {
    if (!confirm("このプランを削除しますか？")) return;
    await deletePlan.mutateAsync(planId);
    navigate("/plans");
  };

  const handleClone = async () => {
    const cloned = await clonePlan.mutateAsync(planId);
    navigate(`/plans/${cloned.id}`);
  };

  if (isLoading) {
    return (
      <p className="text-center text-muted-foreground py-12">読み込み中...</p>
    );
  }

  if (isError || !plan) {
    return (
      <p className="text-center text-red-500 py-12">
        プランが見つかりませんでした
      </p>
    );
  }

  return (
    <div className="max-w-2xl mx-auto space-y-6">
      <Card>
        <CardHeader>
          <div className="flex items-start justify-between gap-4">
            <CardTitle className="text-2xl">{plan.title}</CardTitle>
            <Badge variant="secondary">{plan.visibility}</Badge>
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          {plan.description && (
            <div>
              <h3 className="text-sm font-medium text-muted-foreground">
                説明
              </h3>
              <p className="mt-1 whitespace-pre-wrap">{plan.description}</p>
            </div>
          )}
          {plan.destination && (
            <div>
              <h3 className="text-sm font-medium text-muted-foreground">
                行き先
              </h3>
              <p className="mt-1">📍 {plan.destination}</p>
            </div>
          )}
          {(plan.start_date || plan.end_date) && (
            <div>
              <h3 className="text-sm font-medium text-muted-foreground">
                日程
              </h3>
              <p className="mt-1">
                {formatDate(plan.start_date)}
                {plan.end_date && ` 〜 ${formatDate(plan.end_date)}`}
              </p>
            </div>
          )}
          {plan.budget != null && (
            <div>
              <h3 className="text-sm font-medium text-muted-foreground">
                予算
              </h3>
              <p className="mt-1">{formatBudget(plan.budget)}</p>
            </div>
          )}
          <div>
            <h3 className="text-sm font-medium text-muted-foreground">
              作成者
            </h3>
            <p className="mt-1">{plan.owner?.name}</p>
          </div>

          <div className="flex gap-2 pt-4">
            {isOwner && (
              <>
                <Button asChild>
                  <Link to={`/plans/${plan.id}/edit`}>編集</Link>
                </Button>
                <Button
                  variant="destructive"
                  onClick={handleDelete}
                  disabled={deletePlan.isPending}
                >
                  削除
                </Button>
              </>
            )}
            {isAuthenticated && (
              <Button
                variant="outline"
                onClick={handleClone}
                disabled={clonePlan.isPending}
              >
                クローン
              </Button>
            )}
          </div>
        </CardContent>
      </Card>

      <PlanActivitiesSection
        planId={plan.id}
        isOwner={!!isOwner}
        startDate={plan.start_date}
        endDate={plan.end_date}
      />
    </div>
  );
}
