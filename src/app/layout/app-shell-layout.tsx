import { useCallback, useEffect, useRef, useState } from "react";

import { Coins, LogIn, LogOut, Menu, Sparkles, UserRound } from "lucide-react";
import { Outlet, useLocation } from "react-router";

import {
  createPassportLoginUrl,
  createPassportLogoutUrl,
  getAppNavItemByPath,
} from "@/app/navigation";
import type {
  CurrentSessionResponse,
  SessionUser,
} from "@/features/auth/api/session";
import { getCurrentSession } from "@/features/auth/api/session";
import { Badge } from "@/components/ui/badge";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { TryOnSidebar } from "@/features/virtual-try-on/components/try-on-sidebar";

const emptySession: CurrentSessionResponse = {
  loggedIn: false,
  user: null,
};

export type AppShellOutletContext = {
  refreshSession: () => Promise<void>;
};

type AppSidebarContentProps = {
  isSessionLoading: boolean;
  isLoggedIn: boolean;
  points: number | null;
  sessionHint: string;
  onNavigate?: () => void;
};

function getDisplayName(user: SessionUser | null | undefined) {
  return (
    user?.name ||
    user?.email ||
    (user?.uuid ? `用户 ${user.uuid.slice(0, 8)}` : "未登录")
  );
}

function getUserSubline(user: SessionUser | null | undefined) {
  return (
    user?.email ||
    (user?.uuid
      ? `UID ${user.uuid.slice(0, 8)}`
      : "登录后显示头像、昵称与积分信息")
  );
}

function AppSidebarContent({
  isSessionLoading,
  isLoggedIn,
  points,
  sessionHint,
  onNavigate,
}: AppSidebarContentProps) {
  return (
    <div className="flex h-full flex-col gap-5 p-4">
      <div className="flex items-center gap-3 px-2 pt-1">
        <span className="flex size-10 items-center justify-center rounded-2xl bg-primary text-primary-foreground shadow-[0_10px_24px_rgba(16,185,129,0.22)]">
          <Sparkles className="size-5" />
        </span>
        <div>
          <p className="text-sm font-semibold tracking-tight">AI Clothing</p>
          <p className="text-xs text-muted-foreground">虚拟试衣工作台</p>
        </div>
      </div>
      <TryOnSidebar
        isSessionLoading={isSessionLoading}
        isLoggedIn={isLoggedIn}
        points={points}
        sessionHint={sessionHint}
        onNavigate={onNavigate}
      />
    </div>
  );
}

export function AppShellLayout() {
  const { pathname, search, hash } = useLocation();
  const currentItem = getAppNavItemByPath(pathname);
  const redirectURI = `${pathname}${search}${hash}` || "/try-on";
  const [session, setSession] = useState<CurrentSessionResponse>(emptySession);
  const [isSessionLoading, setIsSessionLoading] = useState(true);
  const [sessionHint, setSessionHint] =
    useState("登录后显示头像、昵称与积分信息");
  const [isUserMenuOpen, setIsUserMenuOpen] = useState(false);
  const [isMobileSidebarOpen, setIsMobileSidebarOpen] = useState(false);
  const closeMenuTimerRef = useRef<number | null>(null);
  const isPointerInUserMenuRef = useRef(false);

  const clearCloseMenuTimer = useCallback(() => {
    if (closeMenuTimerRef.current !== null) {
      window.clearTimeout(closeMenuTimerRef.current);
      closeMenuTimerRef.current = null;
    }
  }, []);

  const openUserMenu = useCallback(() => {
    isPointerInUserMenuRef.current = true;
    clearCloseMenuTimer();
    setIsUserMenuOpen(true);
  }, [clearCloseMenuTimer]);

  const scheduleCloseUserMenu = useCallback(() => {
    isPointerInUserMenuRef.current = false;
    clearCloseMenuTimer();
    closeMenuTimerRef.current = window.setTimeout(() => {
      if (!isPointerInUserMenuRef.current) {
        setIsUserMenuOpen(false);
      }
      closeMenuTimerRef.current = null;
    }, 160);
  }, [clearCloseMenuTimer]);

  const refreshSession = useCallback(async () => {
    try {
      const nextSession = await getCurrentSession();
      setSession(nextSession);
      setSessionHint(
        nextSession.loggedIn
          ? getUserSubline(nextSession.user)
          : "登录后显示头像、昵称与积分信息",
      );
    } catch (error) {
      setSession(emptySession);
      setSessionHint(
        error instanceof Error ? error.message : "登录态读取失败，请稍后重试",
      );
    } finally {
      setIsSessionLoading(false);
    }
  }, []);

  useEffect(() => {
    void refreshSession();
  }, [refreshSession]);

  useEffect(() => {
    return () => {
      clearCloseMenuTimer();
    };
  }, [clearCloseMenuTimer]);

  useEffect(() => {
    setIsMobileSidebarOpen(false);
  }, [pathname]);

  const sessionUser = session.user ?? null;
  const isLoggedIn = session.loggedIn && !!sessionUser;
  const displayName = isSessionLoading
    ? "正在同步..."
    : getDisplayName(sessionUser);
  const userSubline = isSessionLoading
    ? "正在同步 Passport 登录态..."
    : isLoggedIn
      ? getUserSubline(sessionUser)
      : sessionHint;
  const userInitial = displayName.trim().slice(0, 1).toUpperCase() || "U";

  return (
    <div className="min-h-screen bg-background">
      <div className="mx-auto grid min-h-screen max-w-[1920px] xl:grid-cols-[240px_minmax(0,1fr)]">
        <aside className="hidden bg-muted/35 xl:sticky xl:top-0 xl:block xl:h-screen">
          <AppSidebarContent
            isSessionLoading={isSessionLoading}
            isLoggedIn={isLoggedIn}
            points={sessionUser?.points ?? null}
            sessionHint={sessionHint}
          />
        </aside>

        <div className="min-w-0">
          <header className="sticky top-0 z-40 bg-background/80 shadow-[0_1px_0_rgba(15,23,42,0.05)] backdrop-blur-xl">
            <div className="flex min-h-16 items-center justify-between gap-4 px-4 py-3 md:px-6">
              <div className="flex min-w-0 flex-1 items-start gap-3">
                <Sheet
                  open={isMobileSidebarOpen}
                  onOpenChange={setIsMobileSidebarOpen}
                >
                  <SheetTrigger asChild>
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon"
                      className="mt-0.5 shrink-0 rounded-2xl xl:hidden"
                      aria-label="打开菜单"
                    >
                      <Menu className="size-5" />
                    </Button>
                  </SheetTrigger>
                  <SheetContent
                    side="left"
                    className="w-[min(88vw,320px)] border-r-0 p-0 sm:max-w-none"
                  >
                    <SheetHeader className="sr-only">
                      <SheetTitle>导航菜单</SheetTitle>
                      <SheetDescription>
                        切换 AI Clothing 的功能页面
                      </SheetDescription>
                    </SheetHeader>
                    <AppSidebarContent
                      isSessionLoading={isSessionLoading}
                      isLoggedIn={isLoggedIn}
                      points={sessionUser?.points ?? null}
                      sessionHint={sessionHint}
                      onNavigate={() => setIsMobileSidebarOpen(false)}
                    />
                  </SheetContent>
                </Sheet>

                <div className="min-w-0 flex-1">
                  <p className="text-[11px] font-semibold uppercase tracking-[0.18em] text-muted-foreground">
                    Workspace
                  </p>
                  <div className="mt-1 flex items-center gap-2">
                    <h1 className="truncate text-lg font-semibold tracking-tight">
                      {currentItem.title}
                    </h1>
                    {currentItem.status !== "active" && (
                      <Badge
                        variant="secondary"
                        className="hidden bg-primary/8 text-foreground sm:inline-flex"
                      >
                        即将上线
                      </Badge>
                    )}
                  </div>
                  <p className="mt-1 hidden truncate text-sm text-muted-foreground sm:block">
                    {currentItem.description}
                  </p>
                </div>
              </div>

              <div className="flex items-center gap-2 md:gap-3">
                {isSessionLoading ? (
                  <Button
                    type="button"
                    variant="ghost"
                    className="rounded-xl"
                    disabled
                  >
                    正在同步
                  </Button>
                ) : isLoggedIn ? (
                  <DropdownMenu
                    modal={false}
                    open={isUserMenuOpen}
                    onOpenChange={(open) => {
                      clearCloseMenuTimer();

                      if (open) {
                        setIsUserMenuOpen(true);
                        return;
                      }

                      if (!isPointerInUserMenuRef.current) {
                        setIsUserMenuOpen(false);
                      }
                    }}
                  >
                    <DropdownMenuTrigger asChild>
                      <button
                        type="button"
                        className="flex cursor-pointer items-center gap-3 rounded-2xl bg-muted/55 px-2.5 py-2 text-left transition-colors hover:bg-muted/80 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/30 sm:px-3"
                        onPointerEnter={openUserMenu}
                        onPointerLeave={scheduleCloseUserMenu}
                      >
                        <Avatar size="lg" className="bg-primary/10">
                          <AvatarImage
                            src={sessionUser?.avatar || undefined}
                            alt={displayName}
                          />
                          <AvatarFallback className="bg-primary/10 text-primary">
                            {userInitial || <UserRound className="size-5" />}
                          </AvatarFallback>
                        </Avatar>
                        <div className="hidden min-w-0 sm:block">
                          <div className="flex items-center gap-2">
                            <p className="max-w-[180px] truncate text-sm font-medium">
                              {displayName}
                            </p>
                            <Badge
                              variant="secondary"
                              className="bg-background/80 text-[11px] text-muted-foreground"
                            >
                              Passport
                            </Badge>
                            <Badge
                              variant="secondary"
                              className="bg-primary/10 text-[11px] text-primary"
                            >
                              <Coins className="size-3.5" />
                              {sessionUser.points.toLocaleString()} 积分
                            </Badge>
                          </div>
                          <p className="max-w-[240px] truncate text-xs text-muted-foreground">
                            {userSubline}
                          </p>
                        </div>
                      </button>
                    </DropdownMenuTrigger>

                    <DropdownMenuContent
                      align="end"
                      sideOffset={0}
                      className="w-64 rounded-2xl p-2"
                      onPointerEnter={openUserMenu}
                      onPointerLeave={scheduleCloseUserMenu}
                    >
                      <DropdownMenuLabel className="px-2 py-2">
                        <div className="space-y-1">
                          <div className="flex items-center gap-2">
                            <span className="truncate text-sm font-semibold text-foreground">
                              {displayName}
                            </span>
                            <Badge
                              variant="secondary"
                              className="bg-primary/10 text-[11px] text-primary"
                            >
                              <Coins className="size-3.5" />
                              {sessionUser.points.toLocaleString()} 积分
                            </Badge>
                          </div>
                          <p className="truncate text-xs font-normal text-muted-foreground">
                            {userSubline}
                          </p>
                        </div>
                      </DropdownMenuLabel>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem
                        variant="destructive"
                        onSelect={() =>
                          window.location.assign(
                            createPassportLogoutUrl(redirectURI),
                          )
                        }
                      >
                        <LogOut className="size-4" />
                        退出登录
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                ) : (
                  <Button
                    type="button"
                    className="rounded-xl"
                    onClick={() =>
                      window.location.assign(
                        createPassportLoginUrl(redirectURI),
                      )
                    }
                  >
                    <LogIn className="size-4" />
                    登录
                  </Button>
                )}
              </div>
            </div>
          </header>

          <main className="px-4 py-4 md:px-6 md:py-5">
            <Outlet context={{ refreshSession }} />
          </main>
        </div>
      </div>
    </div>
  );
}
