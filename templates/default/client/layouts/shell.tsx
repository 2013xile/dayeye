import { AppShell, type NavigationItem } from "../ui/blocks/app-shell";
import {
  CircleHelp,
  Settings,
  ArrowLeft,
  Sun,
  House,
  LogOut,
} from "lucide-react";
import { Link, useLocation } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { api, type User, useLocale } from "../lib";
import mark from "../dayeye-logo.svg?raw";
import type { Setup } from "../pages/auth";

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
  setup,
  user,
  children,
}: {
  setup: Setup;
  user: User;
  children: ReactNode;
}) {
  const { t } = useLocale();
  const { appName: name, appLogo: logo } = setup;
  const location = useLocation();
  const appearance = location.pathname === "/settings/appearance";
  const settings = appearance || location.pathname === "/settings";
  const backToApp = settings
    ? (location.state.backToApp ?? { to: "/", search: {} })
    : { to: location.pathname, search: location.search };
  const title = appearance
    ? t("settings.appearance")
    : settings
      ? t("settings.general")
      : t("common.home");

  const settingsItem: NavigationItem = {
    label: t("common.settings"),
    icon: Settings,
    renderLink: (props) => (
      <Link to="/settings" state={{ backToApp }} {...props} />
    ),
  };
  return (
    <AppShell
      name={name}
      title={title}
      toggleLabel={t("common.toggleSidebar")}
      header={(rail, close) =>
        settings ? (
          <Link
            onClick={close}
            {...backToApp}
            className={
              "flex gap-2 h-9 items-center hover:bg-sidebar-accent " +
              (rail ? "justify-center" : "px-2")
            }
            title={t("common.back")}
            aria-label={t("common.back")}
          >
            <ArrowLeft size={16} />
            {!rail && t("common.back")}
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
      group={settings ? t("common.app") : t("common.workspace")}
      items={
        settings
          ? [
              {
                label: t("settings.general"),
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
                label: t("settings.appearance"),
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
                label: t("common.home"),
                icon: House,
                href: "/",
                active: location.pathname === "/",
              },
            ]
      }
      secondary={
        settings
          ? undefined
          : [
              {
                label: t("common.help"),
                icon: CircleHelp,
                href: t("common.docsUrl"),
                target: "_blank",
              },
            ]
      }
      settings={settings ? undefined : settingsItem}
      user={user}
      actions={[
        {
          label: t("auth.logout"),
          icon: LogOut,
          onClick: async () => {
            await api("session", undefined, "DELETE");
            window.location.assign("/");
          },
        },
      ]}
    >
      {children}
    </AppShell>
  );
}
