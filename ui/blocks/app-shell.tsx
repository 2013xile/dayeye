import { Dialog } from "@base-ui/react/dialog";
import { Menu } from "@base-ui/react/menu";
import { EllipsisVertical, PanelLeft, type LucideIcon } from "lucide-react";
import {
  useState,
  useEffect,
  useRef,
  type ReactNode,
  type ComponentProps,
} from "react";
import { Button } from "../components/button";

type ShellUser = { displayName: string; email: string };
type MenuAction = { label: string; icon: LucideIcon; onClick: () => void };
export type NavigationItem = {
  label: string;
  icon: LucideIcon;
  active?: boolean;
  href?: string;
  target?: "_blank";
  onClick?: () => void;
  renderLink?: (props: ComponentProps<"a">) => ReactNode;
};
type SidebarSlot = (rail: boolean, close: () => void) => ReactNode;
function Identity({
  user,
  rail,
  inMenu = false,
}: {
  user: ShellUser;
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
  actions,
  user,
  desktop,
  rail,
}: {
  user: ShellUser;
  desktop: boolean;
  actions: MenuAction[];
  rail: boolean;
}) {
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
            {actions.map(({ label, icon: Icon, onClick }) => (
              <Menu.Item
                key={label}
                className="flex w-full items-center gap-2 px-2 py-1.5 outline-none cursor-pointer data-highlighted:bg-accent"
                onClick={onClick}
              >
                <Icon size={15} />
                {label}
              </Menu.Item>
            ))}
          </Menu.Popup>
        </Menu.Positioner>
      </Menu.Portal>
    </Menu.Root>
  );
}

export function AppShell({
  name,
  title,
  header,
  sidebarTop,
  group,
  items,
  secondary,
  settings,
  user,
  actions,
  accountError,
  toggleLabel,
  toolbar,
  children,
  contained = false,
}: {
  name: string;
  title: ReactNode;
  header?: SidebarSlot;
  sidebarTop?: SidebarSlot;
  group?: string;
  items: NavigationItem[];
  secondary?: readonly NavigationItem[];
  settings?: NavigationItem;
  user: ShellUser;
  actions: MenuAction[];
  accountError?: ReactNode;
  toggleLabel: string;
  toolbar?: ReactNode;
  children: ReactNode;
  contained?: boolean;
}) {
  const container = useRef<HTMLDivElement>(null);
  const [collapsed, setCollapsed] = useState(false);
  const [desktop, setDesktop] = useState(
    () =>
      !contained &&
      typeof window !== "undefined" &&
      matchMedia("(min-width: 768px)").matches,
  );
  const [drawer, setDrawer] = useState(false);
  const rail = desktop && collapsed;
  const close = () => setDrawer(false);
  useEffect(() => {
    if (!contained) {
      const media = matchMedia("(min-width: 768px)");
      const resize = () => setDesktop(media.matches);
      resize();
      media.addEventListener("change", resize);
      return () => media.removeEventListener("change", resize);
    }
    const el = container.current!;
    const observer = new ResizeObserver(([entry]) => {
      // A hidden tab has no layout. Keep the last visible breakpoint.
      if (entry.contentRect.width > 0) setDesktop(entry.contentRect.width >= 560);
    });
    observer.observe(el);
    return () => observer.disconnect();
  }, [contained]);
  useEffect(() => {
    if (desktop) setDrawer(false);
  }, [desktop]);
  function link({
    label,
    icon: Icon,
    active,
    href,
    target,
    onClick,
    renderLink,
  }: NavigationItem) {
    const interactive = renderLink || href || onClick;
    const props = {
      title: label,
      "aria-label": label,
      "aria-current": active ? ("page" as const) : undefined,
      className:
        "flex items-center gap-2 h-9 aria-[current=page]:bg-sidebar-accent aria-[current=page]:font-medium " +
        (interactive ? "hover:bg-sidebar-accent " : "text-sm cursor-default ") +
        (rail ? "justify-center px-0" : "px-2"),
      children: (
        <>
          <Icon size={16} />
          {!rail && label}
        </>
      ),
    };
    if (!interactive) return <span {...props} />;
    if (renderLink) return renderLink({ ...props, onClick: close });
    if (!href)
      return (
        <Button
          variant="ghost"
          {...props}
          className={
            props.className +
            (rail ? " w-full px-0!" : " w-full justify-start!")
          }
          onClick={() => {
            close();
            onClick?.();
          }}
        />
      );
    return (
      <a
        {...props}
        href={href}
        target={target}
        rel={target === "_blank" ? "noopener noreferrer" : undefined}
        onClick={(e) => {
          if (e.metaKey || e.ctrlKey || e.altKey || e.shiftKey) return;
          if (onClick) {
            e.preventDefault();
            onClick();
          }
          close();
        }}
      />
    );
  }
  const inset = rail ? "px-1" : "px-3";
  const sidebar = (
    <div className="flex flex-col h-full overflow-y-auto overflow-x-hidden py-3 bg-sidebar text-sidebar-foreground">
      <div key={group} className={"sidebar-navigation " + inset}>
        {header?.(rail, close)}
        <nav className={"grid gap-1 " + (rail ? "mt-1" : "mt-5")}>
          {!rail && group && (
            <div className="text-xs px-2 text-muted-foreground mb-1.5">
              {group}
            </div>
          )}
          {sidebarTop?.(rail, close)}
          {items.map((item) => (
            <div key={item.label}>{link(item)}</div>
          ))}
        </nav>
      </div>
      <footer className="mt-auto pt-3">
        {secondary?.map((item) => (
          <div key={item.label} className={inset}>
            {link(item)}
          </div>
        ))}
        {settings && <div className={inset}>{link(settings)}</div>}
        <NavUser user={user} desktop={desktop} rail={rail} actions={actions} />
        {accountError}
      </footer>
    </div>
  );
  const Main = contained ? "div" : "main";
  const position = contained ? "absolute" : "fixed";
  return (
    <div
      ref={container}
      className={
        contained
          ? "relative isolate h-96 overflow-hidden bg-sidebar text-sm"
          : "md:py-2 md:pr-2"
      }
    >
      {desktop ? (
        <aside
          className={
            position +
            " inset-y-0 left-0 z-20 motion-safe:transition-[width] " +
            (rail ? "w-14" : "w-64")
          }
        >
          {sidebar}
        </aside>
      ) : (
        <Dialog.Root open={drawer} onOpenChange={setDrawer}>
          <Dialog.Portal container={contained ? container : undefined}>
            <Dialog.Backdrop
              className={position + " inset-0 bg-black/40 z-20"}
            />
            <Dialog.Popup
              render={<aside />}
              className={
                position +
                " z-30 inset-y-0 left-0 w-64 max-w-full motion-safe:transition-transform data-starting-style:-translate-x-full"
              }
            >
              <Dialog.Title className="sr-only">{name}</Dialog.Title>
              {sidebar}
            </Dialog.Popup>
          </Dialog.Portal>
        </Dialog.Root>
      )}
      <Main
        className={
          "bg-background motion-safe:transition-[margin-left] " +
          (contained
            ? "h-full overflow-auto border-l "
            : "md:border min-h-dvh md:min-h-[calc(100dvh-16px)] ") +
          (desktop ? (rail ? "ml-14" : "ml-64") : "")
        }
      >
        <header className="sticky top-0 z-10 bg-background/95 backdrop-blur border-b h-12 flex items-center px-3 gap-3">
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={toggleLabel}
            aria-expanded={desktop ? !rail : drawer}
            onClick={() =>
              desktop ? setCollapsed(!collapsed) : setDrawer(true)
            }
          >
            <PanelLeft size={16} />
          </Button>
          <span className="border-l pl-3 mr-auto truncate">{title}</span>
          {toolbar}
        </header>
        {children}
      </Main>
    </div>
  );
}
