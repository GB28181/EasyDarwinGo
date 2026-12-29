import { StrictMode, lazy, Suspense } from "react";
import { createRoot } from "react-dom/client";
import { QueryClientProvider } from "@tanstack/react-query";
import { createBrowserRouter, RouterProvider } from "react-router-dom";
import { queryClient } from "@/lib/query-client";
import { Layout } from "@/components/layout";
import { LoginPage } from "@/pages/login";
import "@/index.css";

const DashboardPage = lazy(() => import("@/pages/dashboard").then(m => ({ default: m.DashboardPage })));
const PushersPage = lazy(() => import("@/pages/pushers").then(m => ({ default: m.PushersPage })));
const PlayersPage = lazy(() => import("@/pages/players").then(m => ({ default: m.PlayersPage })));
const RecordersPage = lazy(() => import("@/pages/recorders").then(m => ({ default: m.RecordersPage })));
const UsersPage = lazy(() => import("@/pages/users").then(m => ({ default: m.UsersPage })));
const AboutPage = lazy(() => import("@/pages/about").then(m => ({ default: m.AboutPage })));

const router = createBrowserRouter([
  { path: "/login", element: <LoginPage /> },
  {
    path: "/",
    element: <Layout />,
    children: [
      { index: true, element: <Suspense fallback={<p>加载中...</p>}><DashboardPage /></Suspense> },
      { path: "pushers", element: <Suspense fallback={<p>加载中...</p>}><PushersPage /></Suspense> },
      { path: "players", element: <Suspense fallback={<p>加载中...</p>}><PlayersPage /></Suspense> },
      { path: "recorders", element: <Suspense fallback={<p>加载中...</p>}><RecordersPage /></Suspense> },
      { path: "users", element: <Suspense fallback={<p>加载中...</p>}><UsersPage /></Suspense> },
      { path: "about", element: <Suspense fallback={<p>加载中...</p>}><AboutPage /></Suspense> },
    ],
  },
]);

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
);
