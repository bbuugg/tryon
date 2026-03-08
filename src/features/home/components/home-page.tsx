import { useEffect, useState } from "react"

import { ArrowRight, Images, Shirt, Sparkles, Wand2 } from "lucide-react"
import { Link } from "react-router"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Spinner } from "@/components/ui/spinner"
import { getPublicTryOnTaskList, resolveTryOnFileUrl } from "@/features/virtual-try-on/api/try-on"
import { fitPriorityLabels, garmentTypeLabels, workspaceGoals } from "@/features/virtual-try-on/data/mock"
import type { TryOnTaskListItem } from "@/features/virtual-try-on/types"

const capabilityCards = [
  { title: "真人试衣生成", description: "上传模特图与服饰图，快速生成自然贴合的试衣效果。", icon: Sparkles },
  { title: "服饰素材复用", description: "围绕电商拍摄、选款比稿与风格验证，持续积累可复用素材。", icon: Shirt },
  { title: "公开案例展示", description: "首页可直接浏览公开试衣结果，方便做风格参考与对外演示。", icon: Images },
]

const quickStats = [
  { label: "精选内容", value: "AI 试衣" },
  { label: "核心体验", value: "智能换装" },
  { label: "案例展示", value: "公开案例" },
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
    <div className="space-y-6">
      <Card className="overflow-hidden rounded-3xl border-0 bg-[radial-gradient(circle_at_top_left,rgba(244,114,182,0.16),transparent_30%),radial-gradient(circle_at_top_right,rgba(251,191,36,0.16),transparent_28%),linear-gradient(135deg,rgba(255,255,255,0.96),rgba(255,247,237,0.92))] shadow-[0_24px_60px_rgba(15,23,42,0.08)]">
        <CardContent className="grid gap-6 px-6 py-7 lg:grid-cols-[minmax(0,1.15fr)_minmax(320px,0.85fr)] lg:px-8 lg:py-8">
          <div className="space-y-5">
            <Badge className="rounded-full bg-primary/10 px-3 py-1 text-primary hover:bg-primary/10">
              AI Try On · 首页
            </Badge>
            <div className="space-y-3">
              <h2 className="max-w-3xl text-3xl font-semibold tracking-tight md:text-4xl">
                在这里快速体验 AI 试衣，查看真实案例，找到你想要的上身效果。
              </h2>
              <p className="max-w-2xl text-sm leading-7 text-muted-foreground md:text-base">
                上传人物与服饰图片，即可生成自然贴合的试衣结果；你也可以先浏览公开案例，获取搭配灵感与效果参考。
              </p>
            </div>
            <div className="flex flex-wrap items-center gap-3">
              <Button asChild size="lg" className="rounded-2xl px-4">
                <Link to="/try-on">
                  进入 AI 试衣
                  <ArrowRight className="size-4" />
                </Link>
              </Button>
              <Button asChild variant="outline" size="lg" className="rounded-2xl px-4">
                <a href="#public-showcase">查看公开案例</a>
              </Button>
            </div>
            <div className="grid gap-3 md:grid-cols-3">
              {quickStats.map((item) => (
                <div key={item.label} className="rounded-2xl border border-border/70 bg-background/80 px-4 py-3 shadow-sm">
                  <p className="text-xs font-medium uppercase tracking-[0.14em] text-muted-foreground">{item.label}</p>
                  <p className="mt-2 text-base font-semibold tracking-tight">{item.value}</p>
                </div>
              ))}
            </div>
          </div>

          <div className="grid gap-3 self-start">
            {capabilityCards.map((item) => {
              const Icon = item.icon
              return (
                <div key={item.title} className="rounded-3xl border border-border/70 bg-background/78 p-4 shadow-[0_12px_30px_rgba(15,23,42,0.04)] backdrop-blur-sm">
                  <div className="flex items-start gap-3">
                    <span className="flex size-11 shrink-0 items-center justify-center rounded-2xl bg-primary/10 text-primary">
                      <Icon className="size-5" />
                    </span>
                    <div>
                      <p className="text-base font-semibold tracking-tight">{item.title}</p>
                      <p className="mt-1 text-sm leading-6 text-muted-foreground">{item.description}</p>
                    </div>
                  </div>
                </div>
              )
            })}
          </div>
        </CardContent>
      </Card>

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_360px]">
        <Card className="rounded-3xl bg-card/78 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
          <CardHeader>
            <div className="flex items-center gap-2 text-primary">
              <Wand2 className="size-4" />
              <span className="text-sm font-medium">使用方式</span>
            </div>
            <CardTitle className="text-2xl">上传图片，快速生成自然真实的试衣效果</CardTitle>
            <CardDescription className="text-sm leading-6">
              从浏览案例到开始试衣，整个过程更直接，也更容易让用户快速理解这项能力能带来的效果。
            </CardDescription>
          </CardHeader>
          <CardContent className="grid gap-3 md:grid-cols-3">
            {workspaceGoals.map((goal, index) => (
              <div key={goal} className="rounded-2xl border border-border/70 bg-background/80 p-4">
                <p className="text-xs font-semibold uppercase tracking-[0.14em] text-muted-foreground">0{index + 1}</p>
                <p className="mt-2 text-sm leading-6 text-foreground">{goal}</p>
              </div>
            ))}
          </CardContent>
        </Card>

        <Card className="rounded-3xl bg-card/78 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
          <CardHeader>
            <CardTitle className="text-xl">推荐入口</CardTitle>
            <CardDescription>适合首页场景的快速操作入口。</CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            <Button asChild className="h-auto w-full justify-between rounded-2xl px-4 py-3">
              <Link to="/try-on">
                <span className="text-left">
                  <span className="block text-sm font-medium">开始新的 AI 试衣</span>
                  <span className="mt-1 block text-xs text-primary-foreground/80">上传图片，立即生成试衣效果</span>
                </span>
                <ArrowRight className="size-4" />
              </Link>
            </Button>
            <Button asChild variant="outline" className="h-auto w-full justify-between rounded-2xl px-4 py-3">
              <Link to="/settings/models">
                <span className="text-left">
                  <span className="block text-sm font-medium">查看系统配置</span>
                  <span className="mt-1 block text-xs text-muted-foreground">管理模型、用户与任务配置</span>
                </span>
                <ArrowRight className="size-4" />
              </Link>
            </Button>
          </CardContent>
        </Card>
      </div>

      <section id="public-showcase">
        <Card className="rounded-3xl bg-card/78 shadow-[0_16px_40px_rgba(15,23,42,0.05)]">
          <CardHeader>
            <div className="flex items-center gap-2 text-primary">
              <Images className="size-4" />
              <span className="text-sm font-medium">公开试衣数据</span>
            </div>
            <CardTitle className="text-2xl">最近公开案例</CardTitle>
            <CardDescription className="text-sm leading-6">
              首页会拉取公开分享的试衣结果，便于展示最近的成片风格和效果参考。
            </CardDescription>
          </CardHeader>
          <CardContent>
            {publicFeedState.status === "loading" && (
              <div className="flex min-h-52 items-center justify-center rounded-3xl border border-dashed border-border/80 bg-muted/25">
                <div className="flex items-center gap-3 text-sm text-muted-foreground">
                  <Spinner className="size-4 text-primary" />
                  正在加载公开试衣案例...
                </div>
              </div>
            )}

            {publicFeedState.status === "error" && (
              <div className="rounded-3xl border border-dashed border-border/80 bg-muted/25 p-6 text-center">
                <p className="text-base font-medium">公开试衣栏目暂时无法读取</p>
                <p className="mt-2 text-sm text-muted-foreground">{publicFeedState.message}</p>
              </div>
            )}

            {publicFeedState.status === "ready" && publicFeedState.list.length === 0 && (
              <div className="rounded-3xl border border-dashed border-border/80 bg-muted/25 p-6 text-center">
                <p className="text-base font-medium">还没有公开试衣案例</p>
                <p className="mt-2 text-sm text-muted-foreground">当任务被设置为公开后，这里会自动展示最近的已完成结果。</p>
              </div>
            )}

            {publicFeedState.status === "ready" && publicFeedState.list.length > 0 && (
              <div className="space-y-4">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <p className="text-sm text-muted-foreground">
                    当前展示 <span className="font-medium text-foreground">{publicFeedState.list.length}</span> 条公开案例
                    {publicFeedState.total > publicFeedState.list.length ? ` / 共 ${publicFeedState.total} 条` : ""}
                  </p>
                  <Button asChild variant="outline" className="rounded-2xl">
                    <Link to="/try-on">去工作台查看更多</Link>
                  </Button>
                </div>

                <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
                  {publicFeedState.list.map((task) => (
                    <Link key={task.taskNo} to={`/try-on/${task.taskNo}`} className="group block">
                      <Card className="h-full overflow-hidden rounded-3xl border-border/70 bg-background/85 transition-transform duration-200 group-hover:-translate-y-1 group-hover:shadow-[0_18px_40px_rgba(15,23,42,0.08)]">
                        <div className="aspect-[4/5] overflow-hidden bg-muted">
                          <img
                            src={resolveTryOnFileUrl(task.resultImageUrl || task.modelImageUrl)}
                            alt={truncateText(task.resultSummary || task.prompt, 24)}
                            className="h-full w-full object-contain transition-transform duration-300 group-hover:scale-[1.02]"
                          />
                        </div>
                        <CardContent className="space-y-3 p-4">
                          <div className="flex flex-wrap gap-2">
                            <Badge variant="secondary" className="rounded-full bg-primary/10 text-primary hover:bg-primary/10">
                              {garmentTypeLabels[task.garmentType]}
                            </Badge>
                            <Badge variant="secondary" className="rounded-full bg-secondary/80">
                              {fitPriorityLabels[task.fitPriority]}
                            </Badge>
                          </div>
                          <div>
                            <p className="text-base font-semibold tracking-tight">
                              {truncateText(task.resultSummary || task.prompt, 30)}
                            </p>
                            <p className="mt-1 text-sm leading-6 text-muted-foreground">
                              {truncateText(task.prompt, 46)}
                            </p>
                          </div>
                          <div className="flex items-center justify-between gap-3 text-xs text-muted-foreground">
                            <span>{formatDateTime(task.finishedAt || task.createdAt)}</span>
                            <span className="font-medium text-primary">查看详情</span>
                          </div>
                        </CardContent>
                      </Card>
                    </Link>
                  ))}
                </div>
              </div>
            )}
          </CardContent>
        </Card>
      </section>
    </div>
  )
}