import { NavLink, Outlet, useNavigate } from "react-router-dom";
import { useUserInfo, useLogout } from "@/lib/api";
import { Button } from "@/components/ui/button";
import {
  LayoutDashboard, Video, Play, CircleDot, Users, Info, LogOut, RotateCcw,
} from "lucide-react";

const navItems = [
  { to: "/", icon: LayoutDashboard, label: "首页" },
  { to: "/pushers", icon: Video, label: "推流列表" },
  { to: "/players", icon: Play, label: "拉流列表" },
  { to: "/recorders", icon: CircleDot, label: "录像" },
  { to: "/users", icon: Users, label: "用户管理" },
  { to: "/about", icon: Info, label: "版本信息" },
];

export function Layout() {
  const { data: user } = useUserInfo();
  const logout = useLogout();
  const navigate = useNavigate();

  if (!user) {
    navigate("/login");
    return null;
  }

  return (
    <div className="flex h-screen bg-background">
      <aside className="flex w-56 flex-col border-r border-border bg-card">
        <div className="flex h-14 items-center border-b border-border px-4">
          <span className="text-lg font-bold text-primary">EasyDarwin</span>
        </div>
        <nav className="flex-1 space-y-1 p-2">
          {navItems.map(({ to, icon: Icon, label }) => (
            <NavLink
              key={to}
              to={to}
              end={to === "/"}
              className={({ isActive }) =>
                `flex items-center gap-3 rounded-md px-3 py-2 text-sm transition-colors ${
                  isActive ? "bg-primary text-primary-foreground" : "text-foreground hover:bg-muted"
                }`
              }
            >
              <Icon size={16} />
              {label}
            </NavLink>
          ))}
        </nav>
        <div className="border-t border-border p-3">
          <div className="mb-2 text-sm text-muted-foreground">{user.name}</div>
          <div className="flex gap-2">
            <Button variant="outline" size="sm" className="flex-1" onClick={() => navigate("/restart")}>
              <RotateCcw size={14} /> 重启
            </Button>
            <Button variant="outline" size="sm" className="flex-1" onClick={() => logout.mutate()}>
              <LogOut size={14} /> 退出
            </Button>
          </div>
        </div>
      </aside>
      <main className="flex-1 overflow-auto p-6">
        <Outlet />
      </main>
    </div>
  );
}
