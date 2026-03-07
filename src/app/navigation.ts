import { Clock3, Layers3, Shirt, Sparkles, type LucideIcon } from "lucide-react"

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

export type AppNavItem = FeatureNavItem & {
  href: string
  icon: LucideIcon
}

export const appNavItems: AppNavItem[] = featureNavItems.map((item) => ({
  ...item,
  href: featureRouteMap[item.key],
  icon: featureIconMap[item.key],
}))

export function getAppNavItemByPath(pathname: string) {
  return (
    appNavItems.find((item) => pathname === item.href || pathname.startsWith(`${item.href}/`)) ??
    appNavItems[0]
  )
}

export function createPassportLoginUrl(redirectURI: string) {
  return `/login?redirect_uri=${encodeURIComponent(redirectURI)}`
}

export function createPassportLogoutUrl(redirectURI: string) {
  return `/logout?redirect_uri=${encodeURIComponent(redirectURI)}`
}