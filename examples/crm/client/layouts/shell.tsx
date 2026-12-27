import { Dialog } from "@base-ui/react/dialog";
import { Menu } from "@base-ui/react/menu";
import {
  type LucideIcon,
  Settings,
  ArrowLeft,
  Sun,
  House,
  Users,
  PanelLeft,
  EllipsisVertical,
  LogOut,
} from "lucide-react";
import { Link, useLocation } from "@tanstack/react-router";
import { useState, useEffect, type ReactNode } from "react";
import { Button } from "../components/ui/button";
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

function Identity({
  user,
  rail,
  inMenu = false,
}: {
  user: User;
  rail?: boolean;
  inMenu?: boolean;
}) {
  return (
    <>
      <span
        className={`border size-8 grid place-items-center shrink-0 text-xs font-semibold ${inMenu ? "bg-muted" : "bg-background"}`}
      >
        {Array.from(user.displayName)[0]}
      </span>
      {!rail && (
        <span className="grid min-w-0 text-xs text-left leading-tight">
          <span className="truncate font-medium">{user.displayName}</span>
          <span className="truncate text-[11px] text-muted-foreground">
            {user.email}
          </span>
        </span>
      )}
    </>
  );
}

function NavUser({
  user,
  desktop,
  rail,
}: {
  user: User;
  desktop: boolean;
  rail: boolean;
}) {
  const { t } = useLocale();
  return (
    <Menu.Root>
      <Menu.Trigger
        id="account"
        aria-label={user.email}
        title={user.email}
        className={
          "w-full flex gap-2 items-center py-2 hover:bg-accent data-popup-open:bg-accent text-xs " +
          (rail ? "justify-center px-0" : "px-5")
        }
      >
        <Identity user={user} rail={rail} />
        {!rail && (
          <EllipsisVertical
            size={16}
            className="ml-auto shrink-0 text-muted-foreground"
          />
        )}
      </Menu.Trigger>
      <Menu.Portal>
        <Menu.Positioner
          className="z-50"
          side={desktop ? "right" : "top"}
          align="end"
          sideOffset={4}
        >
          <Menu.Popup className="border shadow-md bg-popover text-popover-foreground w-56 p-1 text-xs">
            <div className="flex gap-2 items-center p-2">
              <Identity user={user} inMenu />
            </div>
            <Menu.Separator className="border-t my-1 -mx-1" />
            <Menu.Item
              className="flex w-full items-center gap-2 px-2 py-1.5 outline-none cursor-pointer data-highlighted:bg-accent"
              onClick={async () => {
                await api("session", undefined, "DELETE");
                window.location.assign("/");
              }}
            >
              <LogOut size={15} />
              {t("退出登录", "Log out")}
            </Menu.Item>
          </Menu.Popup>
        </Menu.Positioner>
      </Menu.Portal>
    </Menu.Root>
  );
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
  const [collapsed, setCollapsed] = useState(false);
  const [desktop, setDesktop] = useState(
    () => matchMedia("(min-width: 768px)").matches,
  );
  const [drawer, setDrawer] = useState(false);
  const rail = desktop && collapsed;
  useEffect(() => {
    const media = matchMedia("(min-width: 768px)");
    function resize() {
      setDesktop(media.matches);
      setDrawer(false);
    }
    media.addEventListener("change", resize);
    return () => media.removeEventListener("change", resize);
  }, []);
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
  const navItem =
    "flex items-center gap-2 h-9 hover:bg-sidebar-accent aria-[current=page]:bg-sidebar-accent aria-[current=page]:font-medium " +
    (rail ? "justify-center px-0" : "px-2");
  function link(label: string, Icon: LucideIcon) {
    return {
      className: navItem,
      title: label,
      "aria-label": label,
      onClick: () => setDrawer(false),
      children: (
        <>
          <Icon size={16} />
          {!rail && label}
        </>
      ),
    };
  }
  const sidebar = (
    <div className="flex flex-col h-full overflow-y-auto overflow-x-hidden py-3 bg-sidebar">
      <nav
        key={settings ? "settings" : "app"}
        className={"sidebar-navigation grid gap-1 " + (rail ? "px-1" : "px-3")}
      >
        {settings ? (
          <>
            <Link
              {...backToApp}
              {...link(t("返回应用", "Back to app"), ArrowLeft)}
            />
            {!rail && (
              <p className="px-2 mt-6 mb-2 text-muted-foreground text-xs">
                {t("应用", "App")}
              </p>
            )}
            <Link
              to="/settings"
              activeOptions={{ exact: true }}
              state={{ backToApp }}
              {...link(t("通用", "General"), Settings)}
            />
            <Link
              to="/settings/appearance"
              state={{ backToApp }}
              {...link(t("外观", "Appearance"), Sun)}
            />
          </>
        ) : (
          <>
            <div
              className={
                "flex h-11 min-w-0 items-center " +
                (rail ? "justify-center" : "px-2")
              }
            >
              <Brand name={name} logo={logo} rail={rail} />
            </div>
            {!rail && (
              <p className="px-2 mt-6 mb-2 text-muted-foreground text-xs">
                {t("工作区", "Workspace")}
              </p>
            )}
            <a
              href="/"
              aria-current={!crm ? "page" : undefined}
              {...link(t("首页", "Home"), House)}
            />
            <a
              href="/customers"
              aria-current={crm ? "page" : undefined}
              {...link(t("客户跟进", "Customers"), Users)}
            />
          </>
        )}
      </nav>
      <footer className="mt-auto pt-3">
        {!settings && (
          <div className={rail ? "px-1" : "px-3"}>
            <Link
              to="/settings"
              state={{ backToApp }}
              {...link(t("设置", "Settings"), Settings)}
            />
          </div>
        )}
        <NavUser user={user} desktop={desktop} rail={rail} />
      </footer>
    </div>
  );
  return (
    <div className="md:py-2 md:pr-2">
      {desktop ? (
        <aside
          className={
            "fixed inset-y-0 left-0 z-20 motion-safe:transition-[width] " +
            (rail ? "w-14" : "w-64")
          }
        >
          {sidebar}
        </aside>
      ) : (
        <Dialog.Root open={drawer} onOpenChange={setDrawer}>
          <Dialog.Portal>
            <Dialog.Backdrop className="fixed inset-0 bg-black/40 z-20" />
            <Dialog.Popup
              render={<aside />}
              className="fixed z-30 inset-y-0 left-0 w-64"
            >
              <Dialog.Title className="sr-only">{name}</Dialog.Title>
              {sidebar}
            </Dialog.Popup>
          </Dialog.Portal>
        </Dialog.Root>
      )}
      <main
        className={
          "bg-background md:border min-h-dvh md:min-h-[calc(100dvh-16px)] motion-safe:transition-[margin-left] " +
          (rail ? "md:ml-14" : "md:ml-64")
        }
      >
        <header className="sticky top-0 z-10 bg-background/95 backdrop-blur border-b h-12 flex items-center px-3 gap-3">
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="Toggle Sidebar"
            aria-expanded={desktop ? !rail : drawer}
            onClick={() =>
              desktop ? setCollapsed(!collapsed) : setDrawer(true)
            }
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
