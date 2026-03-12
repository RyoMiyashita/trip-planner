import { Link } from "react-router-dom";
import { useGroups } from "@/hooks/api";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Users } from "lucide-react";

export function GroupsPage() {
  const { data: groups, isLoading, isError } = useGroups();

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">グループ</h1>
        <Button asChild>
          <Link to="/groups/new">新しいグループ</Link>
        </Button>
      </div>

      {isLoading ? (
        <p className="text-center text-muted-foreground py-12">読み込み中...</p>
      ) : isError ? (
        <p className="text-center text-red-500 py-12">
          グループの取得に失敗しました
        </p>
      ) : groups && groups.length > 0 ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {groups.map((group) => (
            <Link key={group.id} to={`/groups/${group.id}`}>
              <Card className="hover:shadow-md transition-shadow h-full">
                <CardHeader className="pb-2">
                  <CardTitle className="text-lg line-clamp-1">
                    {group.name}
                  </CardTitle>
                </CardHeader>
                <CardContent className="text-sm text-muted-foreground space-y-2">
                  {group.description && (
                    <p className="line-clamp-2">{group.description}</p>
                  )}
                  <div className="flex items-center gap-1">
                    <Users className="h-4 w-4" />
                    <span>{group.members?.length ?? 0} メンバー</span>
                  </div>
                  {group.plan && <p>📋 {group.plan.title}</p>}
                </CardContent>
              </Card>
            </Link>
          ))}
        </div>
      ) : (
        <p className="text-center text-muted-foreground py-12">
          グループはまだありません
        </p>
      )}
    </div>
  );
}
