import { AppShell, type NavigationItem } from "../ui/blocks/app-shell";
import {
  CircleHelp,
  Settings,
  ArrowLeft,
  Sun,
  House,
  LogOut,
  Users,
} from "lucide-react";
import { Link, useLocation } from "@tanstack/react-router";
import { type ReactNode } from "react";

import { api, type User, useLocale } from "../lib";
import mark from "../dayeye-logo.svg?raw";
export function Brand({
  name,
  logo,
  rail = false,
}: {
  name: string;
  logo?: string;
  rail?: boolean;
}) {
  return (
    <a
      href="/"
      aria-label={name}
      title={name}
      className="brand-lockup text-base min-w-0"
    >
      {logo ? (
        <img
          className="size-7 shrink-0 object-contain"
          alt=""
          src={
            logo.startsWith("<svg")
              ? "data:image/svg+xml," + encodeURIComponent(logo)
              : logo
          }
        />
      ) : (
        <span
          aria-hidden
          className="shrink-0 [&>svg]:size-7"
          dangerouslySetInnerHTML={{ __html: mark }}
        />
      )}
      {!rail && <span className="brand-wordmark truncate">{name}</span>}
    </a>
  );
}
declare module "@tanstack/react-router" {
  interface HistoryState {
    backToApp?: { to: string; search: Record<string, unknown> };
  }
}

export function Shell({
  name,
  logo,
  user,
  children,
}: {
  name: string;
  logo?: string;
  user: User;
  children: ReactNode;
}) {
  const { t } = useLocale();
  const location = useLocation();
  const crm = location.pathname === "/customers";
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

  const settingsItem: NavigationItem = {
    label: t("设置", "Settings"),
    icon: Settings,
    renderLink: (props) => (
      <Link to="/settings" state={{ backToApp }} {...props} />
    ),
  };
  return (
    <AppShell
      name={name}
      title={title}
      toggleLabel="Toggle Sidebar"
      header={(rail, close) =>
        settings ? (
          <Link
            onClick={close}
            {...backToApp}
            className={
              "flex gap-2 h-9 items-center hover:bg-sidebar-accent " +
              (rail ? "justify-center" : "px-2")
            }
            title={t("返回应用", "Back to app")}
            aria-label={t("返回应用", "Back to app")}
          >
            <ArrowLeft size={16} />
            {!rail && t("返回应用", "Back to app")}
          </Link>
        ) : (
          <div
            className={
              "flex h-11 min-w-0 items-center " +
              (rail ? "justify-center" : "px-2")
            }
          >
            <Brand name={name} logo={logo} rail={rail} />
          </div>
        )
      }
      group={settings ? t("应用", "App") : t("工作区", "Workspace")}
      items={
        settings
          ? [
              {
                label: t("通用", "General"),
                icon: Settings,
                renderLink: (props) => (
                  <Link
                    to="/settings"
                    activeOptions={{ exact: true }}
                    state={{ backToApp }}
                    {...props}
                  />
                ),
              },
              {
                label: t("外观", "Appearance"),
                icon: Sun,
                renderLink: (props) => (
                  <Link
                    to="/settings/appearance"
                    state={{ backToApp }}
                    {...props}
                  />
                ),
              },
            ]
          : [
              {
                label: t("首页", "Home"),
                icon: House,
                href: "/",
                active: location.pathname === "/",
              },
              {
                label: t("客户跟进", "Customers"),
                icon: Users,
                href: "/customers",
                active: crm,
              },
            ]
      }
      secondary={
        settings
          ? undefined
          : [
              {
                label: t("帮助文档", "Get Help"),
                icon: CircleHelp,
                href: t(
                  "https://dayeye.dev/zh/docs",
                  "https://dayeye.dev/docs",
                ),
                target: "_blank",
              },
            ]
      }
      settings={settings ? undefined : settingsItem}
      user={user}
      actions={[
        {
          label: t("退出登录", "Log out"),
          icon: LogOut,
          onClick: async () => {
            await api("session", undefined, "DELETE");
            window.location.assign("/");
          },
        },
      ]}
      toolbar={
        crm && (
          <span className="text-xs bg-muted px-2 py-1">
            {user.role === "sales"
              ? t("销售", "Sales")
              : user.role === "manager"
                ? t("主管", "Manager")
                : user.role === "admin"
                  ? t("管理员", "Admin")
                  : t("无权限", "No access")}
          </span>
        )
      }
    >
      {children}
    </AppShell>
  );
}
