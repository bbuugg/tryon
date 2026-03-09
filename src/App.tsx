import { Sparkles } from "lucide-react"
import { createBrowserRouter, Link, Navigate, RouterProvider } from "react-router"

import { AppShellLayout } from "@/app/layout/app-shell-layout"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { SessionProvider } from "@/features/auth/store/session-store"
import { HomePage } from "@/features/home"
import { MePage } from "@/features/profile"
import { SystemSettingsPage } from "@/features/settings/pages/system-settings-page"
import { VirtualTryOnPage } from "@/features/virtual-try-on"

const router = createBrowserRouter([
  {
    element: <AppShellLayout />,
    children: [
      { index: true, element: <HomePage /> },
      { path: "/me", element: <MePage /> },
      { path: "/try-on", element: <VirtualTryOnPage /> },
      { path: "/try-on/:taskNo", element: <VirtualTryOnPage /> },
      { path: "/settings", element: <Navigate to="/settings/models" replace /> },
      { path: "/settings/models", element: <SystemSettingsPage /> },
      { path: "/settings/users", element: <SystemSettingsPage /> },
      { path: "/settings/tasks", element: <SystemSettingsPage /> },
      {
        path: "/wardrobe",
        element: (
          <FeaturePlaceholderPage
            title="数字衣橱"
            description="这里将沉淀服装素材、标签管理和常用搭配能力。"
          />
        ),
      },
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
        element: (
          <FeaturePlaceholderPage
            title="风格工作台"
            description="这里会继续扩展换背景、换姿势和商品图生成等能力。"
          />
        ),
      },
    ],
  },
  { path: "*", element: <Navigate to="/" replace /> },
])

function App() {
  return (
    <SessionProvider>
      <RouterProvider router={router} />
    </SessionProvider>
  )
}

type FeaturePlaceholderPageProps = {
  title: string
  description: string
}

function FeaturePlaceholderPage({ title, description }: FeaturePlaceholderPageProps) {
  return (
    <div className="mx-auto flex min-h-[calc(100vh-10rem)] max-w-3xl items-center justify-center">
      <Card className="w-full rounded-3xl bg-card/78 ring-0 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
        <CardHeader>
          <div className="flex items-center gap-2 text-primary">
            <Sparkles className="size-4" />
            <span className="text-sm font-medium">模块建设中</span>
          </div>
          <CardTitle className="text-2xl">{title}</CardTitle>
          <CardDescription className="text-sm leading-6">{description}</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-wrap items-center gap-3">
          <Button asChild>
            <Link to="/try-on">先去 AI 试衣</Link>
          </Button>
          <p className="text-sm text-muted-foreground">
            公共布局和路由已就绪，后续可以直接在这个路由下接入真实业务页面。
          </p>
        </CardContent>
      </Card>
    </div>
  )
}

export default App
