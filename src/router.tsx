import { createBrowserRouter, Navigate } from "react-router";

import { AppShellLayout } from "@/app/layout/app-shell-layout";
import { HomePage } from "@/features/home";
import { MePage } from "@/features/profile";
import { SystemSettingsPage } from "@/features/settings/pages/system-settings-page";
import { VideoStudioPage, VideoStudioListPage } from "@/features/video-studio";
import { VirtualTryOnPage } from "@/features/virtual-try-on";
import { WardrobeWorkflowPage } from "@/features/wardrobe";
import { FeaturePlaceholderPage } from "./features/placeholder";

const router = createBrowserRouter([
  {
    element: <AppShellLayout />,
    children: [
      { index: true, element: <HomePage /> },
      { path: "/me", element: <MePage /> },
      { path: "/try-on", element: <VirtualTryOnPage /> },
      { path: "/try-on/:taskNo", element: <VirtualTryOnPage /> },
      { path: "/wardrobe", element: <WardrobeWorkflowPage /> },
      { path: "/wardrobe/:taskNo", element: <WardrobeWorkflowPage /> },
      {
        path: "/settings",
        element: <Navigate to="/settings/models" replace />,
      },
      { path: "/settings/models", element: <SystemSettingsPage /> },
      { path: "/settings/users", element: <SystemSettingsPage /> },
      { path: "/settings/tasks", element: <SystemSettingsPage /> },
      {
        path: "/history",
        element: (
          <FeaturePlaceholderPage
            title="生成历史"
            description="这里会集中展示试衣任务记录、筛选和版本对比。"
          />
        ),
      },
      {
        path: "/studio",
        element: <VideoStudioListPage />,
      },
      {
        path: "/studio/:projectNo",
        element: <VideoStudioPage />,
      },
    ],
  },
  { path: "*", element: <Navigate to="/" replace /> },
]);

export default router;
