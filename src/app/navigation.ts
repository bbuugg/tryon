import { Clock3, House, Layers3, Settings2, Shirt, Sparkles, type LucideIcon } from "lucide-react"

import { featureNavItems } from "@/features/virtual-try-on/data/mock"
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
  key: FeatureKey | "home" | "settings"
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

export function createPassportLoginUrl(redirectURI: string) {
  return `/login?redirect_uri=${encodeURIComponent(redirectURI)}`
}

export function createPassportLogoutUrl(redirectURI: string) {
  return `/logout?redirect_uri=${encodeURIComponent(redirectURI)}`
}