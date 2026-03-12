import { Outlet, Link, useNavigate } from "react-router-dom";
import { Button } from "@/components/ui/button";
import { useAuth } from "@/hooks/useAuth";
import { MapPin } from "lucide-react";

export function Layout() {
  const { isAuthenticated, user, logout } = useAuth();
  const navigate = useNavigate();

  const handleLogout = () => {
    logout();
    navigate("/");
  };

  return (
    <div className="min-h-screen bg-background">
      <header className="border-b">
        <div className="container mx-auto px-4 h-14 flex items-center justify-between">
          <Link to="/" className="flex items-center gap-2 font-semibold">
            <MapPin className="h-5 w-5" />
            Trip Planner
          </Link>
          <nav className="flex items-center gap-4">
            <Link
              to="/plans"
              className="text-sm text-muted-foreground hover:text-foreground"
            >
              プラン
            </Link>
            {isAuthenticated && (
              <Link
                to="/groups"
                className="text-sm text-muted-foreground hover:text-foreground"
              >
                グループ
              </Link>
            )}
            {isAuthenticated ? (
              <div className="flex items-center gap-2">
                <span className="text-sm text-muted-foreground">
                  {user?.name}
                </span>
                <Button variant="outline" size="sm" onClick={handleLogout}>
                  ログアウト
                </Button>
              </div>
            ) : (
              <div className="flex items-center gap-2">
                <Button variant="ghost" size="sm" asChild>
                  <Link to="/login">ログイン</Link>
                </Button>
                <Button size="sm" asChild>
                  <Link to="/register">登録</Link>
                </Button>
              </div>
            )}
          </nav>
        </div>
      </header>
      <main className="container mx-auto px-4 py-8">
        <Outlet />
      </main>
    </div>
  );
}
