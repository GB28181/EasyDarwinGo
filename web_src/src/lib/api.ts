import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { md5 } from "./utils";

// --- Types ---

export interface ServerInfo {
  Hardware: string;
  RunningTime: string;
  StartUpTime: string;
  Server: string;
  memData: { time: string; "使用": number }[];
  cpuData: { time: string; "使用": number }[];
  pusherData: { time: string; "总数": number }[];
  playerData: { time: string; "总数": number }[];
}

export interface Pusher {
  id: string;
  url: string;
  path: string;
  source: string;
  transType: string;
  inBytes: number;
  outBytes: number;
  startAt: string;
  onlines: number;
}

export interface Player {
  id: string;
  path: string;
  transType: string;
  inBytes: number;
  outBytes: number;
  startAt: string;
}

export interface RecordTask {
  ID: string;
  PlayPath: string;
}

export interface User {
  id: string;
  name: string;
}

export interface PageResponse<T> {
  total: number;
  rows: T[];
}

// --- API client ---

async function api<T>(path: string, params?: Record<string, string | number>): Promise<T> {
  const url = new URL(path, window.location.origin);
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      if (v !== undefined && v !== "") url.searchParams.set(k, String(v));
    }
  }
  const resp = await fetch(url.toString(), { credentials: "same-origin" });
  if (resp.status === 401) {
    window.location.href = "/login";
    throw new Error("Unauthorized");
  }
  if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
  return resp.json();
}

// --- Auth ---

export function useUserInfo() {
  return useQuery<{ id: string; name: string } | null>({
    queryKey: ["userinfo"],
    queryFn: async () => {
      try {
        return await api("/api/v1/userinfo");
      } catch {
        return null;
      }
    },
    staleTime: 60 * 1000,
  });
}

export function useLogin() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async ({ username, password }: { username: string; password: string }) => {
      return api("/api/v1/login", { username, password: md5(password) });
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["userinfo"] });
      window.location.href = "/";
    },
  });
}

export function useLogout() {
  return useMutation({
    mutationFn: () => api("/api/v1/logout"),
    onSuccess: () => { window.location.href = "/login"; },
  });
}

export function useDefaultLoginInfo() {
  return useQuery<{ username: string; password: string }>({
    queryKey: ["defaultlogininfo"],
    queryFn: () => api("/api/v1/defaultlogininfo"),
    staleTime: Infinity,
  });
}

// --- Server ---

export function useServerInfo() {
  return useQuery<ServerInfo>({
    queryKey: ["serverinfo"],
    queryFn: () => api("/api/v1/serverinfo"),
    refetchInterval: 5000,
  });
}

export function useRestart() {
  return useMutation({ mutationFn: () => api("/api/v1/restart") });
}

// --- Pushers ---

export function usePushers(params: { start?: number; limit?: number; q?: string } = {}) {
  return useQuery<PageResponse<Pusher>>({
    queryKey: ["pushers", params],
    queryFn: () => api("/api/v1/pushers", params as Record<string, string | number>),
    refetchInterval: 5000,
  });
}

// --- Players ---

export function usePlayers(params: { start?: number; limit?: number; q?: string } = {}) {
  return useQuery<PageResponse<Player>>({
    queryKey: ["players", params],
    queryFn: () => api("/api/v1/players", params as Record<string, string | number>),
    refetchInterval: 5000,
  });
}

// --- Streams ---

export function useStreamStart() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (params: { url: string; customPath?: string; transType?: string }) =>
      api("/api/v1/stream/start", params as Record<string, string>),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["pushers"] }),
  });
}

export function useStreamStop() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api("/api/v1/stream/stop", { id }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["pushers"] }),
  });
}

// --- Records ---

export function useRecords() {
  return useQuery<{ code: number; msg: string; data: RecordTask[] }>({
    queryKey: ["records"],
    queryFn: () => api("/api/v1/record"),
    refetchInterval: 5000,
  });
}

export function useStartRecord() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (params: { id: string; path: string }) =>
      api("/api/v1/record/start", params),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["records"] }),
  });
}

// --- Users ---

export function useUsers() {
  return useQuery<PageResponse<User>>({
    queryKey: ["users"],
    queryFn: () => api("/user/list"),
  });
}

export function useUserSave() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (params: { id?: string; name: string }) =>
      api("/user/save", params as Record<string, string>),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["users"] }),
  });
}

export function useUserRemove() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api("/user/remove", { id }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["users"] }),
  });
}

export function useUserResetPwd() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api("/user/resetPwd", { id }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["users"] }),
  });
}

export function useDefaultPwd() {
  return useQuery<string>({
    queryKey: ["defaultPwd"],
    queryFn: () => api("/user/defaultPwd"),
    staleTime: Infinity,
  });
}

export function useModifyPassword() {
  return useMutation({
    mutationFn: (params: { oldPassword: string; newPassword: string }) =>
      api("/user/modify-password", {
        oldPassword: md5(params.oldPassword),
        newPassword: md5(params.newPassword),
      }),
    onSuccess: () => { window.location.href = "/login"; },
  });
}
