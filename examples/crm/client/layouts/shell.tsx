import {
  Globe,
  House,
  Users,
  PanelLeft,
  EllipsisVertical,
  LogOut,
} from "lucide-react";
import { useState, type ReactNode } from "react";
import { Button } from "../components/ui/button";
import { api, type User, useLocale } from "../lib";
import logo from "../dayeye-logo.svg?raw";
export function Brand({ name }: { name: string }) {
  return (
    <a href="/" className="brand-lockup text-base min-w-0">
      <span
        className="[&>svg]:size-7"
        dangerouslySetInnerHTML={{ __html: logo }}
      />
      <span className="brand-wordmark truncate">{name}</span>
    </a>
  );
}
export function Language() {
  const { en, toggle } = useLocale();
  return (
    <Button
      variant="ghost"
      aria-label="Language"
      type="button"
      onClick={toggle}
    >
      <Globe size={14} />
      {en ? "中文" : "English"}
    </Button>
  );
}
export function Shell({
  name,
  user,
  children,
}: {
  name: string;
  user: User;
  children: ReactNode;
}) {
  const { t } = useLocale(),
    [nav, show] = useState(innerWidth >= 768),
    [menu, open] = useState(false);
  const crm = location.pathname === "/customers";
  const title = crm ? t("客户跟进", "Customers") : t("首页", "Home");
  return (
    <div
      className="md:p-2"
      onKeyDown={(e) => {
        if (e.key === "Escape") {
          if (menu) open(false);
          else show(false);
        }
      }}
    >
      {nav && (
        <>
          <button
            aria-label="Close"
            onClick={() => show(false)}
            className="fixed inset-0 bg-black/40 z-20 md:hidden"
          />
          <aside className="fixed inset-y-0 left-0 w-64 z-30 bg-sidebar p-3 flex flex-col">
            <div className="p-2 flex">
              <Brand name={name} />
            </div>
            <p className="px-2 mt-6 mb-2 text-muted-foreground text-xs">
              {t("工作区", "Workspace")}
            </p>
            <a
              className="aria-[current=page]:bg-accent p-2 flex gap-2 items-center"
              aria-current={!crm ? "page" : undefined}
              href="/"
            >
              <House size={16} />
              {t("首页", "Home")}
            </a>
            <a
              href="/customers"
              aria-current={crm ? "page" : undefined}
              className="aria-[current=page]:bg-accent flex p-2 gap-2 items-center"
            >
              <Users size={16} />
              {t("客户跟进", "Customers")}
            </a>
            <div
              className="relative mt-auto"
              onBlur={(e) => {
                if (!e.currentTarget.contains(e.relatedTarget)) open(false);
              }}
            >
              <button
                id="account"
                aria-expanded={menu}
                className="flex gap-2 p-2 w-full items-center hover:bg-muted"
                onClick={() => open(!menu)}
              >
                <span className="bg-background border size-8 grid place-items-center shrink-0">
                  {user.displayName[0]}
                </span>
                <span className="grid min-w-0 text-xs text-left">
                  <span className="truncate">{user.displayName}</span>
                  <span className="truncate text-muted-foreground">
                    {user.email}
                  </span>
                </span>
                <EllipsisVertical size={16} className="ml-auto" />
              </button>
              {menu && (
                <div className="absolute bottom-full md:bottom-0 md:left-full border bg-popover p-2 w-56 shadow-md">
                  <div className="truncate text-xs p-2 border-b">
                    {user.displayName}
                    <br />
                    {user.email}
                  </div>
                  <Button
                    variant="ghost"
                    className="w-full"
                    onClick={async () => {
                      await api("session", undefined, "DELETE");
                      location.assign("/");
                    }}
                  >
                    <LogOut size={15} />
                    {t("退出登录", "Log out")}
                  </Button>
                </div>
              )}
            </div>
          </aside>
        </>
      )}
      <main
        className={
          "bg-background md:border min-h-[calc(100dvh-16px)] " +
          (nav ? "md:ml-62" : "")
        }
      >
        <header className="sticky top-0 z-10 bg-background/95 backdrop-blur border-b h-12 flex items-center px-3 gap-3">
          <Button
            variant="ghost"
            aria-label="Toggle Sidebar"
            onClick={() => show(!nav)}
          >
            <PanelLeft size={16} />
          </Button>
          <span className="border-l pl-3 mr-auto">{title}</span>
          {crm && (
            <span className="text-xs bg-muted px-2 py-1">
              {user.role === "sales"
                ? t("销售", "Sales")
                : user.role === "manager"
                  ? t("主管", "Manager")
                  : user.role === "admin"
                    ? t("管理员", "Admin")
                    : t("无权限", "No access")}
            </span>
          )}
          <Language />
        </header>
        {children}
      </main>
    </div>
  );
}
