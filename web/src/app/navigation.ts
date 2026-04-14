import { Clock3, House, Layers3, Settings2, Shirt, Sparkles, UserRound, type LucideIcon } from "lucide-react"

import { featureNavItems } from "@/features/virtual-try-on/data/mock"
import { getStoredInviteCode, normalizeInviteCode } from "@/features/auth/lib/invite"
import type { FeatureKey, FeatureNavItem } from "@/features/virtual-try-on/types"

const featureRouteMap: Record<FeatureKey, string> = {
  "virtual-try-on": "/try-on",
  wardrobe: "/wardrobe",
  history: "/history",
  studio: "/studio",
}

const featureIconMap: Record<FeatureKey, LucideIcon> = {
  "virtual-try-on": Sparkles,
  wardrobe: Shirt,
  history: Clock3,
  studio: Layers3,
}

export type AppNavItem = Omit<FeatureNavItem, "key"> & {
  key: FeatureKey | "home" | "me" | "settings"
  href: string
  icon: LucideIcon
}

const homeNavItem: AppNavItem = {
  key: "home",
  title: "首页",
  description: "浏览产品介绍、公开案例和 AI 试衣入口。",
  status: "active",
  href: "/",
  icon: House,
}

const meNavItem: AppNavItem = {
  key: "me",
  title: "我的",
  description: "查看当前账号信息、我的作品与积分流水。",
  status: "active",
  href: "/me",
  icon: UserRound,
}

export const appNavItems: AppNavItem[] = [
  homeNavItem,
  ...featureNavItems.map((item) => ({
    ...item,
    href: featureRouteMap[item.key],
    icon: featureIconMap[item.key],
  })),
]

const appRouteItems: AppNavItem[] = [
  ...appNavItems,
  meNavItem,
  {
    key: "settings",
    title: "系统设置",
    description: "维护模型、用户与任务等系统级配置。",
    status: "active",
    href: "/settings",
    icon: Settings2,
  },
]

export function getAppNavItemByPath(pathname: string) {
  return (
    appRouteItems.find((item) => pathname === item.href || pathname.startsWith(`${item.href}/`)) ??
    appNavItems[0]
  )
}

export function createPassportLoginUrl(redirectURI: string, inviteCode?: string | null) {
  const params = new URLSearchParams({ redirect_uri: redirectURI })
  const resolvedInviteCode = normalizeInviteCode(inviteCode) || getStoredInviteCode()

  if (resolvedInviteCode) {
    params.set("invite_code", resolvedInviteCode)
  }

  return `/login?${params.toString()}`
}

export function createPassportLogoutUrl(redirectURI: string) {
  return `/logout?redirect_uri=${encodeURIComponent(redirectURI)}`
}