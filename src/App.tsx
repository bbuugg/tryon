import { Sparkles } from "lucide-react"
import { BrowserRouter, Link, Navigate, Route, Routes } from "react-router"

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

function App() {
  return (
    <SessionProvider>
      <BrowserRouter>
        <Routes>
          <Route element={<AppShellLayout />}>
            <Route index element={<HomePage />} />
            <Route path="/me" element={<MePage />} />
            <Route path="/try-on" element={<VirtualTryOnPage />} />
            <Route path="/try-on/:taskNo" element={<VirtualTryOnPage />} />
            <Route path="/settings" element={<Navigate to="/settings/models" replace />} />
            <Route path="/settings/models" element={<SystemSettingsPage />} />
            <Route path="/settings/users" element={<SystemSettingsPage />} />
            <Route path="/settings/tasks" element={<SystemSettingsPage />} />
            <Route
              path="/wardrobe"
              element={
                <FeaturePlaceholderPage
                  title="数字衣橱"
                  description="这里将沉淀服装素材、标签管理和常用搭配能力。"
                />
              }
            />
            <Route
              path="/history"
              element={
                <FeaturePlaceholderPage
                  title="生成历史"
                  description="这里会集中展示试衣任务记录、筛选和版本对比。"
                />
              }
            />
            <Route
              path="/studio"
              element={
                <FeaturePlaceholderPage
                  title="风格工作台"
                  description="这里会继续扩展换背景、换姿势和商品图生成等能力。"
                />
              }
            />
          </Route>
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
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
