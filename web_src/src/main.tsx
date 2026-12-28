import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClientProvider } from "@tanstack/react-query";
import { createBrowserRouter, RouterProvider } from "react-router-dom";
import { queryClient } from "@/lib/query-client";
import { Layout } from "@/components/layout";
import { DashboardPage } from "@/pages/dashboard";
import { PushersPage } from "@/pages/pushers";
import { PlayersPage } from "@/pages/players";
import { RecordersPage } from "@/pages/recorders";
import { UsersPage } from "@/pages/users";
import { AboutPage } from "@/pages/about";
import { LoginPage } from "@/pages/login";
import "@/index.css";

const router = createBrowserRouter([
  { path: "/login", element: <LoginPage /> },
  {
    path: "/",
    element: <Layout />,
    children: [
      { index: true, element: <DashboardPage /> },
      { path: "pushers", element: <PushersPage /> },
      { path: "players", element: <PlayersPage /> },
      { path: "recorders", element: <RecordersPage /> },
      { path: "users", element: <UsersPage /> },
      { path: "about", element: <AboutPage /> },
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
