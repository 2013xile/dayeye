import {
  Globe,
  Settings,
  ArrowLeft,
  Sun,
  House,
  Users,
  PanelLeft,
  EllipsisVertical,
  LogOut,
} from "lucide-react";
import { Link, useLocation, useNavigate } from "@tanstack/react-router";
import { useState, useRef, type ReactNode } from "react";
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
  const { en, setLanguage } = useLocale();
  return (
    <Button
      variant="ghost"
      aria-label="Language"
      type="button"
      onClick={() => setLanguage(en ? "zh" : "en")}
    >
      <Globe size={14} />
      {en ? "中文" : "English"}
    </Button>
  );
}
declare module "@tanstack/react-router" {
  interface HistoryState {
    backToApp?: { to: string; search: Record<string, unknown> };
  }
}

function Identity({ user, inMenu = false }: { user: User; inMenu?: boolean }) {
  return (
    <>
      <span
        className={`border size-8 grid place-items-center shrink-0 text-xs font-semibold ${inMenu ? "bg-muted" : "bg-background"}`}
      >
        {Array.from(user.displayName)[0]}
      </span>
      <span className="grid min-w-0 text-xs text-left leading-tight">
        <span className="truncate font-medium">{user.displayName}</span>
        <span className="truncate text-[11px] text-muted-foreground">
          {user.email}
        </span>
      </span>
    </>
  );
}

const menuItem =
  "w-full flex items-center justify-start gap-2 px-2 py-1.5 text-xs text-left hover:bg-accent focus-visible:bg-accent";
const navItem =
  "flex items-center gap-2 p-2 hover:bg-sidebar-accent aria-[current=page]:bg-sidebar-accent";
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
  const location = useLocation();
  const crm = location.pathname === "/customers";
  const navigate = useNavigate();
  const trigger = useRef<HTMLButtonElement>(null);
  const appearance = location.pathname === "/settings/appearance";
  const settings = appearance || location.pathname === "/settings";
  const backToApp = settings
    ? (location.state.backToApp ?? { to: "/", search: {} })
    : { to: location.pathname, search: location.search };
  const title = appearance
    ? t("外观", "Appearance")
    : settings
      ? t("通用", "General")
      : crm
        ? t("客户跟进", "Customers")
        : t("首页", "Home");
  function closeMobile() {
    if (innerWidth < 768) show(false);
  }
  return (
    <div
      className="md:p-2"
      onKeyDown={(e) => {
        if (e.key === "Escape") {
          if (menu) {
            open(false);
            trigger.current?.focus();
          } else show(false);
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
            <nav
              key={settings ? "settings" : "app"}
              className="sidebar-navigation"
            >
              {settings ? (
                <>
                  <Link
                    {...backToApp}
                    onClick={closeMobile}
                    className="flex h-11 items-center gap-2 px-2 font-medium hover:bg-sidebar-accent"
                  >
                    <ArrowLeft size={16} /> {t("返回应用", "Back to app")}
                  </Link>
                  <p className="px-2 mt-6 mb-2 text-muted-foreground text-xs">
                    {t("应用", "App")}
                  </p>
                  <Link
                    to="/settings"
                    activeOptions={{ exact: true }}
                    state={{ backToApp }}
                    onClick={closeMobile}
                    className={navItem}
                  >
                    <Settings size={16} /> {t("通用", "General")}
                  </Link>
                  <Link
                    to="/settings/appearance"
                    state={{ backToApp }}
                    onClick={closeMobile}
                    className={navItem}
                  >
                    <Sun size={16} /> {t("外观", "Appearance")}
                  </Link>
                </>
              ) : (
                <>
                  <div className="px-2 flex h-11 items-center">
                    <Brand name={name} />
                  </div>
                  <p className="px-2 mt-6 mb-2 text-muted-foreground text-xs">
                    {t("工作区", "Workspace")}
                  </p>
                  <a
                    className={navItem}
                    aria-current={!crm ? "page" : undefined}
                    href="/"
                  >
                    <House size={16} />
                    {t("首页", "Home")}
                  </a>
                  <a
                    href="/customers"
                    aria-current={crm ? "page" : undefined}
                    className={navItem}
                  >
                    <Users size={16} />
                    {t("客户跟进", "Customers")}
                  </a>
                </>
              )}
            </nav>
            <div
              className="relative mt-auto -mx-3 px-3"
              onBlur={(e) => {
                if (!e.currentTarget.contains(e.relatedTarget)) open(false);
              }}
            >
              <button
                id="account"
                ref={trigger}
                aria-haspopup="menu"
                aria-controls={menu ? "user-menu" : undefined}
                aria-expanded={menu}
                className="flex gap-2.5 p-2 w-full items-center hover:bg-muted"
                onClick={() => open(!menu)}
              >
                <Identity user={user} />
                <EllipsisVertical
                  size={16}
                  className="ml-auto shrink-0 text-muted-foreground"
                />
              </button>
              {menu && (
                <div
                  role="menu"
                  id="user-menu"
                  aria-labelledby="account"
                  className="absolute bottom-full left-3 mb-2 md:bottom-0 md:mb-0 md:left-full md:ml-2 border bg-popover p-1 w-56 shadow-md"
                  onKeyDown={(e) => {
                    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
                      e.preventDefault();
                      const items = e.currentTarget.querySelectorAll("button");
                      (e.target === items[0] ? items[1] : items[0]).focus();
                    }
                  }}
                >
                  <div className="flex items-center gap-2.5 px-2 py-1.5">
                    <Identity user={user} inMenu />
                  </div>
                  <hr className="-mx-1 my-1" />
                  <button
                    type="button"
                    role="menuitem"
                    autoFocus
                    className={menuItem}
                    onClick={() => {
                      open(false);
                      closeMobile();
                      void navigate({ to: "/settings", state: { backToApp } });
                    }}
                  >
                    <Settings size={15} />
                    {t("设置", "Settings")}
                  </button>
                  <hr className="-mx-1 my-1" />
                  <button
                    type="button"
                    role="menuitem"
                    className={menuItem}
                    onClick={async () => {
                      await api("session", undefined, "DELETE");
                      window.location.assign("/");
                    }}
                  >
                    <LogOut size={15} />
                    {t("退出登录", "Log out")}
                  </button>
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
            size="icon-sm"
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
        </header>
        {children}
      </main>
    </div>
  );
}
