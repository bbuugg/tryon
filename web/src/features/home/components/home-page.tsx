import { useEffect, useState } from "react"

import { ArrowRight, Images, Shirt, Sparkles, Wand2 } from "lucide-react"
import { Link } from "react-router"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Spinner } from "@/components/ui/spinner"
import { getPublicTryOnTaskList, resolveTryOnFileUrl } from "@/features/virtual-try-on/api/try-on"
import { fitPriorityLabels, garmentTypeLabels } from "@/features/virtual-try-on/data/mock"
import type { TryOnTaskListItem } from "@/features/virtual-try-on/types"

const features = [
  { title: "真人试衣", icon: Sparkles },
  { title: "素材复用", icon: Shirt },
  { title: "案例展示", icon: Images },
]

type PublicFeedState =
  | { status: "loading" }
  | { status: "error"; message: string }
  | { status: "ready"; list: TryOnTaskListItem[]; total: number }

function formatDateTime(value: string) {
  return value?.trim() || "最近更新"
}

function truncateText(value: string, maxLength: number) {
  const normalized = value.trim()
  if (!normalized) {
    return "查看这组公开试衣案例"
  }
  return normalized.length > maxLength ? `${normalized.slice(0, maxLength)}…` : normalized
}

export function HomePage() {
  const [publicFeedState, setPublicFeedState] = useState<PublicFeedState>({ status: "loading" })

  useEffect(() => {
    let ignore = false

    const loadPublicFeed = async () => {
      setPublicFeedState({ status: "loading" })
      try {
        const response = await getPublicTryOnTaskList(1, 6)
        if (!ignore) {
          setPublicFeedState({ status: "ready", list: response.list, total: response.total })
        }
      } catch (error) {
        if (!ignore) {
          setPublicFeedState({
            status: "error",
            message: error instanceof Error ? error.message : "读取公开试衣案例失败，请稍后重试。",
          })
        }
      }
    }

    void loadPublicFeed()
    return () => {
      ignore = true
    }
  }, [])

  return (
    <div className="space-y-8">
      {/* Hero Section */}
      <div className="relative overflow-hidden rounded-[2rem] bg-gradient-to-br from-primary/5 via-amber-50/50 to-pink-50/50 px-8 py-20 shadow-[0_32px_64px_rgba(15,23,42,0.06)] md:px-16 md:py-28">
        <div className="absolute inset-0 bg-[radial-gradient(circle_at_30%_20%,rgba(244,114,182,0.12),transparent_50%),radial-gradient(circle_at_70%_60%,rgba(251,191,36,0.12),transparent_50%)]" />
        
        <div className="relative mx-auto max-w-4xl text-center">
          <div className="mb-6 inline-flex items-center gap-2 rounded-full bg-primary/10 px-4 py-2 backdrop-blur-sm">
            <Sparkles className="size-4 text-primary" />
            <span className="text-sm font-medium text-primary">AI Try On</span>
          </div>
          
          <h1 className="mb-6 text-5xl font-bold tracking-tight md:text-7xl">
            AI 虚拟试衣
          </h1>
          
          <p className="mb-10 text-lg text-muted-foreground md:text-xl">
            上传图片，即刻生成自然真实的试衣效果
          </p>
          
          <div className="flex flex-wrap items-center justify-center gap-4">
            <Button asChild size="lg" className="h-14 rounded-2xl px-8 text-base shadow-lg shadow-primary/25">
              <Link to="/try-on">
                开始试衣
                <ArrowRight className="ml-2 size-5" />
              </Link>
            </Button>
            <Button asChild variant="outline" size="lg" className="h-14 rounded-2xl px-8 text-base">
              <a href="#showcase">查看案例</a>
            </Button>
          </div>

          {/* Feature Pills */}
          <div className="mt-12 flex flex-wrap items-center justify-center gap-3">
            {features.map((item) => {
              const Icon = item.icon
              return (
                <div
                  key={item.title}
                  className="inline-flex items-center gap-2 rounded-full border border-border/60 bg-background/80 px-4 py-2 backdrop-blur-sm"
                >
                  <Icon className="size-4 text-primary" />
                  <span className="text-sm font-medium">{item.title}</span>
                </div>
              )
            })}
          </div>
        </div>
      </div>

      {/* Quick Actions */}
      <div className="grid gap-4 md:grid-cols-2">
        <Card className="group relative overflow-hidden rounded-3xl border-0 bg-gradient-to-br from-primary/8 to-primary/4 shadow-[0_16px_40px_rgba(15,23,42,0.05)] transition-all hover:shadow-[0_20px_48px_rgba(15,23,42,0.08)]">
          <Link to="/try-on" className="block p-8">
            <div className="mb-4 inline-flex size-14 items-center justify-center rounded-2xl bg-primary text-primary-foreground shadow-lg shadow-primary/25">
              <Wand2 className="size-7" />
            </div>
            <h3 className="mb-2 text-2xl font-semibold">开始新的试衣</h3>
            <p className="text-muted-foreground">上传模特与服饰图片，快速生成试衣效果</p>
            <div className="mt-6 inline-flex items-center gap-2 text-primary">
              <span className="font-medium">立即开始</span>
              <ArrowRight className="size-4 transition-transform group-hover:translate-x-1" />
            </div>
          </Link>
        </Card>

        <Card className="group relative overflow-hidden rounded-3xl border-0 bg-gradient-to-br from-amber-50/80 to-pink-50/80 shadow-[0_16px_40px_rgba(15,23,42,0.05)] transition-all hover:shadow-[0_20px_48px_rgba(15,23,42,0.08)]">
          <Link to="/settings/models" className="block p-8">
            <div className="mb-4 inline-flex size-14 items-center justify-center rounded-2xl bg-gradient-to-br from-amber-500 to-pink-500 text-white shadow-lg">
              <Sparkles className="size-7" />
            </div>
            <h3 className="mb-2 text-2xl font-semibold">系统配置</h3>
            <p className="text-muted-foreground">管理 AI 模型、用户权限与任务配置</p>
            <div className="mt-6 inline-flex items-center gap-2 text-foreground">
              <span className="font-medium">前往设置</span>
              <ArrowRight className="size-4 transition-transform group-hover:translate-x-1" />
            </div>
          </Link>
        </Card>
      </div>

      {/* Public Showcase */}
      <section id="showcase" className="scroll-mt-20">
        <div className="mb-6 flex items-center justify-between">
          <div>
            <div className="mb-2 inline-flex items-center gap-2 text-primary">
              <Images className="size-5" />
              <span className="text-sm font-semibold uppercase tracking-wider">Showcase</span>
            </div>
            <h2 className="text-3xl font-bold tracking-tight">公开案例</h2>
          </div>
          {publicFeedState.status === "ready" && publicFeedState.list.length > 0 && (
            <Button asChild variant="outline" className="rounded-2xl">
              <Link to="/try-on">查看更多</Link>
            </Button>
          )}
        </div>

        {publicFeedState.status === "loading" && (
          <div className="flex min-h-80 items-center justify-center rounded-3xl border border-dashed border-border/60 bg-muted/20">
            <div className="flex items-center gap-3 text-muted-foreground">
              <Spinner className="size-5 text-primary" />
              <span>加载中...</span>
            </div>
          </div>
        )}

        {publicFeedState.status === "error" && (
          <div className="flex min-h-80 items-center justify-center rounded-3xl border border-dashed border-border/60 bg-muted/20">
            <div className="text-center">
              <p className="text-lg font-medium">暂时无法加载</p>
              <p className="mt-2 text-sm text-muted-foreground">{publicFeedState.message}</p>
            </div>
          </div>
        )}

        {publicFeedState.status === "ready" && publicFeedState.list.length === 0 && (
          <div className="flex min-h-80 items-center justify-center rounded-3xl border border-dashed border-border/60 bg-muted/20">
            <div className="text-center">
              <p className="text-lg font-medium">暂无公开案例</p>
              <p className="mt-2 text-sm text-muted-foreground">完成试衣任务后可设置为公开展示</p>
            </div>
          </div>
        )}

        {publicFeedState.status === "ready" && publicFeedState.list.length > 0 && (
          <div className="grid gap-5 md:grid-cols-2 xl:grid-cols-3">
            {publicFeedState.list.map((task) => (
              <Link key={task.taskNo} to={`/try-on/${task.taskNo}`} className="group block">
                <Card className="overflow-hidden rounded-3xl border-border/60 bg-background/90 shadow-[0_8px_24px_rgba(15,23,42,0.04)] transition-all duration-300 hover:-translate-y-2 hover:shadow-[0_20px_48px_rgba(15,23,42,0.1)]">
                  <div className="relative aspect-[3/4] overflow-hidden bg-muted">
                    <img
                      src={resolveTryOnFileUrl(task.resultImageUrl || task.modelImageUrl)}
                      alt={truncateText(task.resultSummary || task.prompt, 24)}
                      className="h-full w-full object-contain transition-transform duration-500 group-hover:scale-105"
                    />
                    <div className="absolute inset-0 bg-gradient-to-t from-black/60 via-transparent to-transparent opacity-0 transition-opacity duration-300 group-hover:opacity-100" />
                  </div>
                  <CardContent className="space-y-3 p-5">
                    <div className="flex flex-wrap gap-2">
                      <Badge variant="secondary" className="rounded-full bg-primary/10 text-primary">
                        {garmentTypeLabels[task.garmentType]}
                      </Badge>
                      <Badge variant="secondary" className="rounded-full">
                        {fitPriorityLabels[task.fitPriority]}
                      </Badge>
                    </div>
                    <p className="line-clamp-2 text-base font-semibold leading-snug">
                      {truncateText(task.resultSummary || task.prompt, 50)}
                    </p>
                    <div className="flex items-center justify-between text-xs text-muted-foreground">
                      <span>{formatDateTime(task.finishedAt || task.createdAt)}</span>
                      <span className="font-medium text-primary opacity-0 transition-opacity group-hover:opacity-100">
                        查看详情 →
                      </span>
                    </div>
                  </CardContent>
                </Card>
              </Link>
            ))}
          </div>
        )}
      </section>
    </div>
  )
}