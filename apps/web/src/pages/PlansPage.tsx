import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { useAuth } from "@/hooks/useAuth";
import { usePlans, useClonePlan } from "@/hooks/api";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";

function formatDate(dateStr?: string) {
  if (!dateStr) return "";
  const d = new Date(dateStr);
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日`;
}

export function PlansPage() {
  const [page, setPage] = useState(1);
  const { isAuthenticated } = useAuth();
  const { data, isLoading, isError } = usePlans(page, 12);
  const clonePlan = useClonePlan();
  const navigate = useNavigate();

  const handleClone = async (e: React.MouseEvent, planId: number) => {
    e.preventDefault();
    e.stopPropagation();
    const cloned = await clonePlan.mutateAsync(planId);
    navigate(`/plans/${cloned.id}`);
  };

  const totalPages = data ? Math.ceil(data.total / data.limit) : 0;

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">プラン一覧</h1>
        {isAuthenticated && (
          <Button asChild>
            <Link to="/plans/new">新しいプラン</Link>
          </Button>
        )}
      </div>

      {isLoading ? (
        <p className="text-center text-muted-foreground py-12">読み込み中...</p>
      ) : isError ? (
        <p className="text-center text-red-500 py-12">
          プランの取得に失敗しました
        </p>
      ) : data?.plans && data.plans.length > 0 ? (
        <>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {data.plans.map((plan) => (
              <Link key={plan.id} to={`/plans/${plan.id}`}>
                <Card className="hover:shadow-md transition-shadow h-full">
                  <CardHeader className="pb-2">
                    <div className="flex items-start justify-between gap-2">
                      <CardTitle className="text-lg line-clamp-1">
                        {plan.title}
                      </CardTitle>
                      <Badge variant="secondary">{plan.visibility}</Badge>
                    </div>
                  </CardHeader>
                  <CardContent className="text-sm text-muted-foreground space-y-2">
                    {plan.destination && <p>📍 {plan.destination}</p>}
                    {plan.start_date && (
                      <p>
                        {formatDate(plan.start_date)}
                        {plan.end_date && ` 〜 ${formatDate(plan.end_date)}`}
                      </p>
                    )}
                    <p>作成者: {plan.owner?.name}</p>
                    {isAuthenticated && (
                      <Button
                        variant="outline"
                        size="sm"
                        onClick={(e) => handleClone(e, plan.id)}
                        disabled={clonePlan.isPending}
                      >
                        クローン
                      </Button>
                    )}
                  </CardContent>
                </Card>
              </Link>
            ))}
          </div>

          {totalPages > 1 && (
            <div className="flex justify-center gap-2">
              <Button
                variant="outline"
                size="sm"
                disabled={page <= 1}
                onClick={() => setPage((p) => p - 1)}
              >
                前へ
              </Button>
              <span className="flex items-center text-sm text-muted-foreground px-2">
                {page} / {totalPages}
              </span>
              <Button
                variant="outline"
                size="sm"
                disabled={page >= totalPages}
                onClick={() => setPage((p) => p + 1)}
              >
                次へ
              </Button>
            </div>
          )}
        </>
      ) : (
        <p className="text-center text-muted-foreground py-12">
          プランはまだありません
        </p>
      )}
    </div>
  );
}
