import { Customers } from "./pages/customers";
import "./style.css";
import { Preferences } from "./preferences";
import { General, Appearance } from "./pages/settings";
import { useEffect } from "react";
import { createRoot } from "react-dom/client";
import {
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
  Outlet,
} from "@tanstack/react-router";
import {
  QueryClient,
  QueryClientProvider,
  useQuery,
} from "@tanstack/react-query";
import { Shell } from "./layouts/shell";
import { Home } from "./pages/home";
import { Auth, type Setup } from "./pages/auth";
import { Spinner } from "./ui/components/spinner";
import { api, ApiError, useLocale, type User } from "./lib";
const client = new QueryClient({
  defaultOptions: { queries: { retry: false, refetchOnWindowFocus: false } },
});
function App() {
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
      <p role="alert">
        {t("服务不可用，请刷新", "Service unavailable. Reload to retry.")}
      </p>
    );
  if (!me.data) return <Auth setup={setup.data} />;
  return (
    <Shell name={setup.data.appName} logo={setup.data.appLogo} user={me.data}>
      <Outlet />
    </Shell>
  );
}
function Missing() {
  const { t } = useLocale();
  return (
    <section className="text-center p-12">
      404 · {t("页面不存在或无权查看", "Page not found or no access")}{" "}
      <a href="/" className="underline">
        {t("返回首页", "Home")}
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
const crm = createRoute({
  getParentRoute: () => root,
  path: "/customers",
  component: Customers,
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
const router = createRouter({
  routeTree: root.addChildren([general, appearance, home, crm]),
});
createRoot(document.getElementById("root")!).render(
  <Preferences>
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </Preferences>,
);
