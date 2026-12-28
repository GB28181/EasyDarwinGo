import { useState } from "react";
import { useLogin, useDefaultLoginInfo } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export function LoginPage() {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const login = useLogin();
  const { data: defaults } = useDefaultLoginInfo();

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (username && password) login.mutate({ username, password });
  };

  return (
    <div className="flex min-h-screen items-center justify-center bg-muted">
      <div className="w-full max-w-sm rounded-lg border border-border bg-card p-8 shadow-sm">
        <h1 className="mb-6 text-center text-2xl font-bold text-primary">EasyDarwin</h1>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <Input
              placeholder={defaults ? `用户名(${defaults.username})` : "用户名"}
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              autoFocus
            />
          </div>
          <div>
            <Input
              type="password"
              placeholder={defaults ? `密码(${defaults.password})` : "密码"}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>
          {login.isError && <p className="text-sm text-red-600">用户名或密码错误</p>}
          <Button type="submit" className="w-full" disabled={!username || !password || login.isPending}>
            {login.isPending ? "登录中..." : "登 录"}
          </Button>
        </form>
      </div>
    </div>
  );
}
