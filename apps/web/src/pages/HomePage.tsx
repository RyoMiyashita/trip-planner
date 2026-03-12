import { Link } from "react-router-dom";
import { MapPin, Users, Calendar } from "lucide-react";
import { useAuth } from "@/hooks/useAuth";
import { usePlans } from "@/hooks/api";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";

function formatDate(dateStr?: string) {
  if (!dateStr) return "";
  const d = new Date(dateStr);
  return `${d.getFullYear()}年${d.getMonth() + 1}月${d.getDate()}日`;
}

export function HomePage() {
  const { isAuthenticated } = useAuth();
  const { data, isLoading } = usePlans(1, 6);

  return (
    <div className="space-y-12">
      <section className="py-16 text-center">
        <h1 className="text-4xl font-bold tracking-tight sm:text-5xl">
          旅行プランを作ろう
        </h1>
        <p className="mt-4 text-lg text-muted-foreground">
          仲間と一緒に旅行を計画し、スケジュールを共有しよう
        </p>
        <div className="mt-8 flex justify-center gap-4">
          {isAuthenticated ? (
            <>
              <Button asChild size="lg">
                <Link to="/plans/new">プランを作成</Link>
              </Button>
              <Button asChild variant="outline" size="lg">
                <Link to="/groups">グループを見る</Link>
              </Button>
            </>
          ) : (
            <>
              <Button asChild size="lg">
                <Link to="/register">無料で始める</Link>
              </Button>
              <Button asChild variant="outline" size="lg">
                <Link to="/plans">プランを探す</Link>
              </Button>
            </>
          )}
        </div>
      </section>

      <section className="grid gap-6 sm:grid-cols-3">
        <div className="text-center space-y-2">
          <MapPin className="mx-auto h-10 w-10 text-primary" />
          <h3 className="font-semibold text-lg">プラン作成</h3>
          <p className="text-sm text-muted-foreground">
            行き先・日程・予算をまとめてプランを作成
          </p>
        </div>
        <div className="text-center space-y-2">
          <Users className="mx-auto h-10 w-10 text-primary" />
          <h3 className="font-semibold text-lg">グループ共有</h3>
          <p className="text-sm text-muted-foreground">
            メンバーを招待してプランをみんなで管理
          </p>
        </div>
        <div className="text-center space-y-2">
          <Calendar className="mx-auto h-10 w-10 text-primary" />
          <h3 className="font-semibold text-lg">スケジュール管理</h3>
          <p className="text-sm text-muted-foreground">
            当日の移動・食事・観光をタイムラインで整理
          </p>
        </div>
      </section>

      <section>
        <div className="flex items-center justify-between mb-6">
          <h2 className="text-2xl font-bold">公開プラン</h2>
          <Button asChild variant="ghost">
            <Link to="/plans">すべて見る →</Link>
          </Button>
        </div>
        {isLoading ? (
          <p className="text-center text-muted-foreground">読み込み中...</p>
        ) : data?.plans && data.plans.length > 0 ? (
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
                  <CardContent className="text-sm text-muted-foreground space-y-1">
                    {plan.destination && <p>📍 {plan.destination}</p>}
                    {plan.start_date && (
                      <p>
                        {formatDate(plan.start_date)}
                        {plan.end_date && ` 〜 ${formatDate(plan.end_date)}`}
                      </p>
                    )}
                    <p>作成者: {plan.owner?.name}</p>
                  </CardContent>
                </Card>
              </Link>
            ))}
          </div>
        ) : (
          <p className="text-center text-muted-foreground">
            公開プランはまだありません
          </p>
        )}
      </section>
    </div>
  );
}
