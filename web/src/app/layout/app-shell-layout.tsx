import { useEffect, useState } from "react";

import { LogIn, LogOut, Menu, QrCode, Settings2, Sparkles, UserRound } from "lucide-react";
import { Outlet, ScrollRestoration, useLocation, useNavigate } from "react-router";

import {
  createPassportLoginUrl,
  createPassportLogoutUrl,
  getAppNavItemByPath,
} from "@/app/navigation";
import type { SessionUser } from "@/features/auth/api/session";
import {
  clearStoredInviteCode,
  getInviteCodeFromSearch,
  getRedirectUriWithoutInviteCode,
  storeInviteCode,
} from "@/features/auth/lib/invite";
import { useSessionStore } from "@/features/auth/store/session-store";
import { Badge } from "@/components/ui/badge";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  HoverCard,
  HoverCardContent,
  HoverCardTrigger,
} from "@/components/ui/hover-card";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { AgreementConsentDialog } from "@/features/virtual-try-on/components/agreement-consent-dialog";
import { TryOnSidebar } from "@/features/virtual-try-on/components/try-on-sidebar";
import { Toaster } from "@/components/ui/sonner";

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
          <p className="text-sm font-semibold tracking-tight">AI Try On</p>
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
  const navigate = useNavigate();
  const currentItem = getAppNavItemByPath(pathname);
  const redirectURI = getRedirectUriWithoutInviteCode(pathname, search, hash, { absolute: true });
  const loginUrl = createPassportLoginUrl(redirectURI);
  const { sessionUser, isLoggedIn, isRoot, isSessionLoading, sessionError } = useSessionStore();
  const [isMobileSidebarOpen, setIsMobileSidebarOpen] = useState(false);
  const [isAgreementDialogOpen, setIsAgreementDialogOpen] = useState(false);

  useEffect(() => {
    const inviteCode = getInviteCodeFromSearch(search);
    if (!inviteCode) {
      return;
    }

    storeInviteCode(inviteCode);
    const nextRelativeUrl = getRedirectUriWithoutInviteCode(pathname, search, hash);
    window.history.replaceState(window.history.state, "", nextRelativeUrl);
  }, [hash, pathname, search]);

  useEffect(() => {
    if (!isLoggedIn) {
      return;
    }

    clearStoredInviteCode();
  }, [isLoggedIn]);

  const sessionHint = sessionError ?? "登录后显示头像、昵称与积分信息";
  const displayName = isSessionLoading
    ? "正在同步..."
    : getDisplayName(sessionUser);
  const userSubline = isSessionLoading
    ? "正在同步登录态..."
    : isLoggedIn
      ? getUserSubline(sessionUser)
      : sessionHint;
  const userInitial = displayName.trim().slice(0, 1).toUpperCase() || "U";

  const openAgreementDialog = () => {
    setIsAgreementDialogOpen(true);
  };

  const handleAgreementDialogOpenChange = (open: boolean) => {
    setIsAgreementDialogOpen(open);
  };

  const handleConfirmLogin = () => {
    window.location.assign(loginUrl);
  };

  return (
    <div className="min-h-screen bg-background">
      <ScrollRestoration />
      <div className="mx-auto grid min-h-screen max-w-[1920px] xl:grid-cols-[270px_minmax(0,1fr)]">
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
                        切换 AI Try On 的功能页面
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
                <HoverCard openDelay={80} closeDelay={120}>
                  <HoverCardTrigger asChild>
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-sm"
                      className="shrink-0 rounded-xl border border-border/60 bg-background/80 shadow-sm hover:bg-muted/70"
                      aria-label="查看微信二维码"
                    >
                      <QrCode className="size-4" />
                    </Button>
                  </HoverCardTrigger>
                  <HoverCardContent
                    align="end"
                    className="w-[220px] rounded-2xl p-3"
                  >
                    <div className="space-y-3">
                      <div className="overflow-hidden rounded-lg border border-border/40 bg-white px-1 py-3 shadow-sm">
                        <img
                          refererrerPolicy="no-referrer"
                          src="https://www.codeemo.cn/wechat-qrcode"
                          alt="微信二维码"
                          className="h-auto w-full rounded-md object-contain"
                        />
                      </div>
                      <div className="space-y-1 text-center">
                        <p className="text-sm font-medium text-foreground">扫码加入群聊</p>
                        <p className="text-xs text-muted-foreground">欢迎进群交流试衣、功能与合作</p>
                      </div>
                    </div>
                  </HoverCardContent>
                </HoverCard>

                {isSessionLoading ? (
                  <Button
                    type="button"
                    variant="ghost"
                    className="rounded-xl"
                    disabled
                    aria-label="正在同步登录态"
                  >
                    <Spinner className="size-4 text-current" />
                  </Button>
                ) : isLoggedIn ? (
                  <>
                    <DropdownMenu modal={false}>
                      <DropdownMenuTrigger asChild>
                        <button
                          type="button"
                          className="flex cursor-pointer items-center gap-2 rounded-xl bg-muted/55 px-2 py-1.5 text-left transition-colors hover:bg-muted/80 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/30 sm:px-2.5"
                        >
                          <Avatar className="bg-primary/10">
                            <AvatarImage
                              src={sessionUser?.avatar || undefined}
                              alt={displayName}
                            />
                            <AvatarFallback className="bg-primary/10 text-primary">
                              {userInitial || <UserRound className="size-5" />}
                            </AvatarFallback>
                          </Avatar>
                          <div className="hidden min-w-0 sm:block">
                            <p className="max-w-[140px] truncate text-[13px] font-medium">
                              {displayName}
                            </p>
                          </div>
                        </button>
                      </DropdownMenuTrigger>

                      <DropdownMenuContent
                        align="end"
                        sideOffset={0}
                        className="w-56 rounded-2xl p-2 ring-0"
                      >
                        <DropdownMenuLabel className="px-2 py-2">
                          <div className="space-y-1">
                            <span className="block truncate text-sm font-semibold text-foreground">
                              {displayName}
                            </span>
                            <p className="truncate text-xs font-normal text-muted-foreground">
                              {userSubline}
                            </p>
                          </div>
                        </DropdownMenuLabel>
                        <DropdownMenuItem onSelect={() => navigate("/me")}>
                          <UserRound className="size-4" />
                          我的
                        </DropdownMenuItem>
                        {isRoot ? (
                          <>
                            <DropdownMenuItem onSelect={() => navigate("/settings/models")}>
                              <Settings2 className="size-4" />
                              系统设置
                            </DropdownMenuItem>
                          </>
                        ) : null}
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
                  </>
                ) : (
                  <Button
                    type="button"
                    className="rounded-xl"
                    onClick={openAgreementDialog}
                  >
                    <LogIn className="size-4" />
                    登录
                  </Button>
                )}
              </div>
            </div>
          </header>

          <main className="px-4 py-4 md:px-6 md:py-5">
            <Outlet />
          </main>
        </div>
      </div>

      <Toaster />
      <AgreementConsentDialog
        open={isAgreementDialogOpen}
        onOpenChange={handleAgreementDialogOpenChange}
        onConfirm={handleConfirmLogin}
      />
    </div>
  );
}
