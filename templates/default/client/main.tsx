import "./style.css";
import { Preferences } from "./preferences";
import { General, Appearance, Security } from "./pages/settings";
import { Component, useEffect, type ReactNode } from "react";
import { createRoot } from "react-dom/client";
import {
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
  Outlet,
  Navigate,
  useLocation,
} from "@tanstack/react-router";
import { QueryClientProvider, useQuery } from "@tanstack/react-query";
import { Shell } from "./layouts/shell";
import { DevicePage } from "./pages/device";
import { Home } from "./pages/home";
import { Alert, AlertDescription } from "@/ui/components/alert";
import { Auth, type Setup } from "./pages/auth";
import { Spinner } from "./ui/components/spinner";
import { Button } from "./ui/components/button";
import { api, ApiError, client, useLocale, type User } from "./lib";
function ErrorFallback() {
  const { t } = useLocale();
  return (
    <main
      role="alert"
      className="grid min-h-dvh place-content-center justify-items-center gap-4 p-6 text-center"
    >
      <h1 className="text-lg font-semibold">{t("errors.unexpected")}</h1>
      <Button onClick={() => window.location.reload()}>
        {t("common.reload")}
      </Button>
    </main>
  );
}

class ErrorBoundary extends Component<{ children: ReactNode }> {
  state = { failed: false };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  render() {
    return this.state.failed ? <ErrorFallback /> : this.props.children;
  }
}

function App() {
  const { pathname, searchStr } = useLocation();
  const { t } = useLocale();
  const setup = useQuery({
    queryKey: ["setup"],
    queryFn: () => api<Setup>("setup"),
  });
  const name = setup.data?.appName;
  useEffect(() => {
    if (name) document.title = name;
  }, [name]);
  const me = useQuery({ queryKey: ["me"], queryFn: () => api<User>("me") });
  if (setup.isPending || me.isPending)
    return (
      <div className="min-h-dvh grid place-items-center">
        <Spinner className="size-5 text-muted-foreground" />
      </div>
    );
  if (
    setup.isError ||
    (me.isError && (!(me.error instanceof ApiError) || me.error.status !== 401))
  )
    return (
      <Alert variant="destructive">
        <AlertDescription>{t("errors.service_unavailable")}</AlertDescription>
      </Alert>
    );
  const params = new URLSearchParams(searchStr);
  if (pathname === "/oauth/authorize") {
    const code = params.get("code") ?? "";
    if (!me.data)
      return (
        <Navigate
          to="/login"
          search={{ next: "/oauth/authorize?code=" + encodeURIComponent(code) }}
          replace
        />
      );
    return (
      <DevicePage key={code} setup={setup.data} user={me.data} code={code} />
    );
  }
  if (!me.data) return <Auth setup={setup.data} />;
  if (pathname === "/login") {
    const next = params.get("next") ?? "";
    const match = /^\/oauth\/authorize\?code=([A-Z2-7]{4}-[A-Z2-7]{4})$/.exec(
      next,
    );
    return match ? (
      <Navigate to="/oauth/authorize" search={{ code: match[1] }} replace />
    ) : (
      <Navigate to="/" replace />
    );
  }
  return (
    <Shell setup={setup.data} user={me.data}>
      <Outlet />
    </Shell>
  );
}
function Missing() {
  const { t } = useLocale();
  return (
    <section className="text-center p-12">
      404 · {t("errors.missing")}{" "}
      <a href="/" className="underline">
        {t("common.backHome")}
      </a>
    </section>
  );
}
const root = createRootRoute({ component: App, notFoundComponent: Missing });
const home = createRoute({
  getParentRoute: () => root,
  path: "/",
  component: Home,
});
const general = createRoute({
  getParentRoute: () => root,
  path: "/settings",
  component: General,
});
const appearance = createRoute({
  getParentRoute: () => root,
  path: "/settings/appearance",
  component: Appearance,
});
const security = createRoute({
  getParentRoute: () => root,
  path: "/settings/security",
  component: Security,
});
const login = createRoute({ getParentRoute: () => root, path: "/login" });
const device = createRoute({
  getParentRoute: () => root,
  path: "/oauth/authorize",
});
const router = createRouter({
  defaultErrorComponent: ErrorFallback,
  routeTree: root.addChildren([
    general,
    appearance,
    security,
    home,
    login,
    device,
  ]),
});
createRoot(document.getElementById("root")!).render(
  <Preferences>
    <QueryClientProvider client={client}>
      <ErrorBoundary>
        <RouterProvider router={router} />
      </ErrorBoundary>
    </QueryClientProvider>
  </Preferences>,
);
