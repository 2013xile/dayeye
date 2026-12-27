import { useState, useEffect, useRef } from "react";
import { useNavigate, useSearch } from "@tanstack/react-router";
import {
  useQuery,
  useQueryClient,
  keepPreviousData,
} from "@tanstack/react-query";
import {
  flexRender,
  useReactTable,
  getCoreRowModel,
  type ColumnDef,
} from "@tanstack/react-table";
import { Plus, X } from "lucide-react";
import { Button } from "../../components/ui/button";
import { Input } from "../../components/ui/input";
import { Spinner } from "../../components/ui/spinner";
import { api, ApiError, useLocale, type User } from "../../lib";
import {
  Select,
  SelectValue,
  SelectTrigger,
  SelectContent,
  SelectItem,
} from "../../components/ui/select";
import { Controller, useForm } from "react-hook-form";

type Customer = {
  id: string;
  name: string;
  ownerName: string;
  stage: string;
  version: number;
  nextFollowUpOn: string | null;
  lastNote: string;
  updatedAt: string;
};
type Activity = {
  id: string;
  note: string;
  stage: string;
  createdAt: string;
  actorName: string;
  nextFollowUpOn: string | null;
};
type Detail = { customer: Customer; items: Activity[]; nextCursor: string };
type List = {
  items: Customer[];
  counts: Record<string, number>;
  nextCursor: string;
  today: string;
  owners: User[];
};
const stages = ["new", "contacted", "quoted", "sampled", "negotiating", "won"];
function useStages() {
  const { en } = useLocale();
  return (k: string) =>
    (en
      ? ["New", "Contacted", "Quoted", "Sampled", "Negotiating", "Won"]
      : ["新线索", "已联系", "已报价", "已寄样", "议价中", "已成交"])[
      stages.indexOf(k)
    ];
}
function Due({ customer: c, today }: { customer: Customer; today: string }) {
  const { t } = useLocale();
  const date = c.nextFollowUpOn;
  if (!date) return <span>{t("已成交", "Won")}</span>;
  const n = (Date.parse(date) - Date.parse(today)) / 86400000;
  return (
    <div className="grid gap-1 text-xs">
      <strong className={n < 0 ? "text-destructive" : ""}>
        {n < 0
          ? t("逾期 " + -n + " 天", -n + "d overdue")
          : n
            ? t(n + " 天后", "In " + n + "d")
            : t("今天", "Today")}
      </strong>
      <span className="text-muted-foreground">{date}</span>
    </div>
  );
}
function canWriteCustomers(user: User) {
  return user.role === "sales" || user.role === "admin";
}
export function Customers() {
  const { t } = useLocale(),
    label = useStages();
  const user = useQueryClient().getQueryData<User>(["me"])!;
  const writable = canWriteCustomers(user);
  const search = useSearch({ strict: false }) as Record<string, string>;
  const navigate = useNavigate();
  const { q = "", stage = "", due = "overdue", cursor = "", id = "" } = search;
  function change(patch: Record<string, string | undefined>) {
    void navigate({
      to: "/customers",
      replace: true,
      search: { ...search, ...patch },
      resetScroll: false,
    });
  }
  const filter = (patch: Record<string, string>) =>
    change({ cursor: undefined, ...patch });
  const params = new URLSearchParams({ q, stage, due, cursor: String(cursor) });
  const list = useQuery({
    queryKey: ["customers", params.toString()],
    queryFn: () => api<List>("customers?" + params),
    placeholderData: keepPreviousData,
  });
  const data = list.data;
  const rows = data?.items ?? [];
  const index = useRef(0);
  const open = (c: Customer, i: number) => {
    index.current = i;
    change({ id: c.id });
  };
  function close() {
    change({ id: undefined });
    requestAnimationFrame(() => {
      const nodes = document.querySelectorAll<HTMLElement>("tbody tr");
      const target =
        document.getElementById("row-" + id) ??
        nodes[Math.min(nodes.length - 1, index.current)] ??
        document.getElementById("query");
      target?.focus({ preventScroll: true });
    });
  }
  useEffect(() => {
    if (cursor && data && !list.isFetching && !rows.length)
      change({ cursor: String(Math.max(0, Number(cursor) - 20)) });
  }, [data, cursor, list.isFetching]);
  const columns: ColumnDef<Customer>[] = [
    {
      header: t("客户名称", "Customer"),
      cell: ({ row: { original: c } }) => (
        <div>
          <strong>{c.name}</strong>
          <div className="truncate text-xs mt-1 text-muted-foreground">
            {c.lastNote || "—"}
          </div>
        </div>
      ),
    },
    {
      header: t("负责人", "Owner"),
      cell: ({ row }) => row.original.ownerName,
      id: "owner",
    },
    {
      header: t("阶段", "Stage"),
      cell: ({ row }) => (
        <span className="bg-muted text-xs px-2 py-1">
          {label(row.original.stage)}
        </span>
      ),
      id: "stage",
    },
    {
      header: t("下次联系", "Next follow-up"),
      cell: ({ row }) => <Due customer={row.original} today={data!.today} />,
    },
    {
      header: t("最近沟通", "Last activity"),
      cell: ({ row }) =>
        row.original.lastNote
          ? new Date(row.original.updatedAt).toLocaleString()
          : "—",
      id: "last",
    },
    {
      header: t("操作", "Action"),
      cell: () => (
        <Button variant="outline" className="text-xs px-2 h-7">
          {t("查看", "Open")}
        </Button>
      ),
    },
  ];
  const table = useReactTable({
    data: rows,
    columns,
    getCoreRowModel: getCoreRowModel(),
    state: { columnVisibility: { owner: user.role !== "sales" } },
  });
  const cards = [
    [
      "all",
      t("全部客户", "All customers"),
      t("当前可见范围总计", "Total visible in your scope"),
      t("全部", "All"),
    ],
    [
      "overdue",
      t("已逾期", "Overdue"),
      t("未成交且超过约定日期", "Open deals past follow-up date"),
      t("优先", "Priority"),
    ],
    [
      "today",
      t("今天联系", "Due today"),
      t("安排在今天跟进", "Scheduled for today"),
      t("今日", "Today"),
    ],
  ];
  const clear = () => filter({ q: "", stage: "", due: "all" });
  if (list.isError)
    return (
      <p role="alert" className="p-6">
        {t("无法读取客户", "Unable to load customers")}{" "}
        <a href="/">{t("返回首页", "Home")}</a>
      </p>
    );
  if (!data)
    return (
      <div className="min-h-48 grid place-items-center">
        <Spinner className="size-5 text-muted-foreground" />
      </div>
    );
  return (
    <section className="crm p-4 md:p-6 grid gap-5 mx-auto max-w-6xl">
      <div className="flex justify-between items-center gap-2">
        <p className="text-muted-foreground text-xs md:text-sm">
          {data.today} ·{" "}
          {writable
            ? t(
                "优先联系已逾期和今天到期的客户",
                "Focus on overdue and due-today customers first",
              )
            : t("本组客户 · 只读", "Team customers · Read only")}
        </p>
        {writable && (
          <Button className="shrink-0" onClick={() => change({ id: "new" })}>
            <Plus size={15} />
            {t("新增客户", "New customer")}
          </Button>
        )}
      </div>
      <div className="grid grid-cols-3 gap-2 md:gap-4">
        {cards.map(([key, title, desc, tag]) => (
          <button
            key={key}
            aria-pressed={due === key}
            data-due={key}
            className={
              "card kpi-card text-left text-muted-foreground text-xs md:text-sm " +
              (due === key ? "is-active" : "")
            }
            onClick={() => filter({ due: key })}
          >
            <div className="flex justify-between">
              {title}
              <span className="hidden lg:inline border px-2 text-xs">
                {tag}
              </span>
            </div>
            <b
              className={
                "block text-2xl md:text-3xl mt-2 " +
                (key === "overdue" ? "text-destructive" : "text-foreground")
              }
            >
              {data.counts[key]}
            </b>
            <span className="hidden md:block mt-2 text-xs">{desc}</span>
          </button>
        ))}
      </div>
      <div className="flex gap-2 items-center flex-wrap">
        <Input
          id="query"
          className="flex-1 max-w-xs"
          placeholder={t("搜索客户名称…", "Search customers…")}
          value={q}
          onChange={(e) => filter({ q: e.target.value })}
        />
        <Select
          value={stage}
          onValueChange={(value) => filter({ stage: value ?? "" })}
        >
          <SelectTrigger aria-label={t("筛选阶段", "Filter stage")}>
            <SelectValue>
              {stage ? label(stage) : t("全部阶段", "All stages")}
            </SelectValue>
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="">{t("全部阶段", "All stages")}</SelectItem>
            {stages.map((s) => (
              <SelectItem key={s} value={s}>
                {label(s)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {(q || stage) && (
          <Button variant="ghost" onClick={clear}>
            {t("清空筛选", "Clear filters")}
          </Button>
        )}
        <span className="hidden xl:block ml-auto text-xs text-muted-foreground">
          {t(
            "↑ ↓ 选择 · Enter 打开 · Esc 关闭",
            "↑ ↓ Navigate · Enter Open · Esc Close",
          )}
        </span>
      </div>
      <div className="border min-w-0" aria-busy={list.isFetching}>
        <table className="w-full text-left">
          <thead>
            <tr>
              {table.getHeaderGroups()[0].headers.map((h) => (
                <th data-col={h.id} key={h.id}>
                  {String(h.column.columnDef.header)}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {table
              .getRowModel()
              .rows.map(({ original: c, index: i, getVisibleCells }) => (
                <tr
                  id={"row-" + c.id}
                  tabIndex={0}
                  key={c.id}
                  onClick={() => open(c, i)}
                  onKeyDown={(e) => {
                    const at = e.currentTarget;
                    if (e.key === "Enter" || e.key === " ") {
                      e.preventDefault();
                      open(c, i);
                    }
                    if (["ArrowDown", "ArrowUp"].includes(e.key)) {
                      e.preventDefault();
                      (
                        (e.key === "ArrowDown"
                          ? at.nextElementSibling
                          : at.previousElementSibling) as HTMLElement
                      )?.focus();
                    }
                  }}
                >
                  {getVisibleCells().map((cell) => (
                    <td data-col={cell.column.id} key={cell.id}>
                      {flexRender(
                        cell.column.columnDef.cell,
                        cell.getContext(),
                      )}
                    </td>
                  ))}
                </tr>
              ))}
          </tbody>
        </table>
        {!rows.length && (
          <div className="text-center p-8">
            {q || stage || due !== "all" ? (
              <>
                {t("没有找到匹配的客户", "No matching customers")}{" "}
                <Button variant="outline" onClick={clear}>
                  {t("清空筛选", "Clear filters")}
                </Button>
              </>
            ) : writable ? (
              <Button onClick={() => change({ id: "new" })}>
                {t("新增第一条", "Create your first customer")}
              </Button>
            ) : (
              t("本组暂无客户", "No customers in your team")
            )}
          </div>
        )}
        <footer className="p-3 flex items-center justify-between text-xs text-muted-foreground border-t">
          {list.isFetching
            ? t("刷新中…", "Updating…")
            : rows.length + " / " + data.counts.all}
          {!!Number(cursor) && (
            <Button
              onClick={() =>
                change({ cursor: String(Math.max(0, Number(cursor) - 20)) })
              }
            >
              {t("上一页", "Previous")}
            </Button>
          )}
          {data.nextCursor && (
            <Button onClick={() => change({ cursor: data.nextCursor })}>
              {t("下一页", "Next")}
            </Button>
          )}
          <span>{t("按下次联系日升序", "Next follow-up ↑")}</span>
        </footer>
      </div>
      {id && (id !== "new" || writable) && (
        <Panel
          key={id}
          id={id}
          user={user}
          list={data}
          close={close}
          created={(c) =>
            change({
              id: c.id,
              due: "all",
              q: c.name,
              stage: "",
              cursor: undefined,
            })
          }
          refresh={async (cid) => {
            const result = await list.refetch();
            if (!result.data || result.error) throw Error();
            return result.data.items.every((c) => c.id !== cid);
          }}
        />
      )}
    </section>
  );
}

type Draft = {
  name: string;
  ownerId: string;
  note: string;
  stage: string;
  nextFollowUpOn: string;
};
function Panel({
  id,
  user,
  list,
  close,
  created,
  refresh,
}: {
  id: string;
  user: User;
  list: List;
  close: () => void;
  created: (c: Customer) => void;
  refresh: (id: string) => Promise<boolean>;
}) {
  const { t } = useLocale(),
    label = useStages();
  const dialog = useRef<HTMLDialogElement>(null);
  const adding = id === "new",
    path = "customers/" + encodeURIComponent(id);
  const [status, set] = useState("");
  const [data, show] = useState<Detail>();
  const [conflict, compare] = useState<Detail>();
  const [uncertain, block] = useState(false);
  const c = data?.customer;
  const tomorrow = new Date(Date.parse(list.today) + 86400000)
    .toISOString()
    .slice(0, 10);
  const {
    register,
    control,
    reset,
    handleSubmit,
    watch,
    setError,
    formState: { errors, isDirty, isSubmitting },
  } = useForm<Draft>({
    defaultValues: { stage: "new", nextFollowUpOn: tomorrow },
  });
  const apply = (d: Detail) => {
    show(d);
    reset({ stage: d.customer.stage, note: "", nextFollowUpOn: tomorrow });
    compare(undefined);
    block(false);
  };
  useEffect(() => {
    const el = dialog.current!;
    el.showModal();
    if (!adding)
      api<Detail>(path)
        .then(apply)
        .catch(() =>
          set(t("页面不存在或无权查看", "Page not found or no access")),
        );
    return () => el.close();
  }, []);
  useEffect(() => {
    if (c)
      dialog.current?.querySelector("textarea")?.focus({ preventScroll: true });
  }, [!!c]);
  useEffect(() => {
    if (!isDirty) return;
    const warn = (e: BeforeUnloadEvent) => {
      e.preventDefault();
      e.returnValue = true;
    };
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [isDirty]);
  const leave = () => {
    if (
      !isSubmitting &&
      (!isDirty || confirm(t("放弃未保存的内容？", "Discard unsaved draft?")))
    )
      close();
  };
  const read = async (lost: boolean) => {
    block(true);
    set(
      lost
        ? t("结果待确认，正在回读…", "Outcome unknown. Checking…")
        : t("正在读取最新版本…", "Reading latest…"),
    );
    try {
      const latest = await api<Detail>(path);
      await refresh(id);
      if (latest.customer.version !== c?.version) compare(latest);
      set(
        lost
          ? t(
              "结果待确认，请核对最新记录，避免重复提交",
              "Outcome unknown. Check the latest record before retrying.",
            )
          : "",
      );
      block(false);
    } catch {
      set(t("回读失败，请重试", "Could not refresh. Retry."));
    }
  };
  const save = handleSubmit(async (draft) => {
    set("");
    const won = draft.stage === "won";
    try {
      if (adding) {
        const result = await api<Customer>("customers", draft);
        created(result);
        return;
      }
      await api(path + "/follow-ups", {
        ...draft,
        nextFollowUpOn: won ? null : draft.nextFollowUpOn,
        expectedVersion: (conflict ?? data)!.customer.version,
      });
      const latest = await api<Detail>(path);
      const moved = await refresh(id);
      apply(latest);
      set(
        t("已保存跟进", "Saved") +
          (moved ? t(" · 已移出当前列表", " · Moved out of this list") : ""),
      );
    } catch (e) {
      if (e instanceof ApiError && e.status === 422) {
        const field = Object.keys(e.fields)[0] as keyof Draft;
        if (field) setError(field, { type: "invalid" }, { shouldFocus: true });
        else set(t("请检查输入", "Check input"));
      } else if (e instanceof ApiError && e.status === 409) await read(false);
      else if (e instanceof ApiError && e.status < 500)
        set(t("无权操作，请刷新", "Access denied. Refresh."));
      else if (!adding) await read(true);
      else {
        block(true);
        await refresh(id).catch(() => {});
        set(
          t(
            "结果待确认，请先搜索客户名称",
            "Outcome unknown. Search by name first.",
          ),
        );
      }
    }
  });
  const stage = watch("stage");
  const err = (k: keyof Draft) =>
    errors[k] && (
      <span role="alert">
        {k === "nextFollowUpOn"
          ? t("日期不能早于 ", "Choose a date on or after ") + list.today
          : t("请检查此项", "Check this field")}
      </span>
    );
  const latest = conflict?.customer;
  return (
    <dialog
      ref={dialog}
      className={
        "bg-background text-foreground border p-6 overflow-y-auto backdrop:bg-black/45 " +
        (adding
          ? "w-96 m-auto"
          : "fixed inset-y-0 ml-auto h-dvh max-h-dvh max-w-full w-[480px]")
      }
      onClick={(e) => {
        if (
          e.clientX < e.currentTarget.getBoundingClientRect().left &&
          e.target === e.currentTarget
        )
          leave();
      }}
      onCancel={(e) => {
        e.preventDefault();
        leave();
      }}
      onKeyDown={(e) => e.stopPropagation()}
    >
      <div className="flex justify-between items-center gap-2 border-b pb-4">
        <div>
          <h2 className="text-lg font-semibold">
            {adding
              ? t("新增客户", "New customer")
              : (c?.name ?? (status ? "404" : t("加载中…", "Loading…")))}{" "}
            {c && <small className="border px-1 text-xs">v{c.version}</small>}
          </h2>
          {c && (
            <p className="text-muted-foreground text-xs mt-1">
              {t("负责人", "Owner")} · {c.ownerName}
              {!canWriteCustomers(user) && t(" · 只读", " · Read only")}
            </p>
          )}
        </div>
        <Button variant="ghost" aria-label="Close" onClick={leave}>
          <X size={16} />
        </Button>
      </div>
      {c && (
        <div className="grid grid-cols-2 gap-4 py-5">
          <div className="grid gap-2">
            {t("下次联系", "Next follow-up")}
            <Due customer={c} today={list.today} />
          </div>
          <div>
            {t("阶段", "Stage")}
            <div className="mt-2 font-medium">{label(c.stage)}</div>
          </div>
        </div>
      )}
      {c?.lastNote && <p className="p-3 bg-muted text-sm mb-4">{c.lastNote}</p>}
      {status && (
        <p role="status" className="border p-3 my-3">
          {status}
        </p>
      )}
      {uncertain && !adding && (
        <Button onClick={() => read(true)}>
          {t("获取最新记录", "Refresh latest")}
        </Button>
      )}
      {latest && (
        <div role="alert" className="border p-3 grid gap-2">
          <b>
            {t("版本冲突 · 服务端最新", "Version conflict · Latest")} v
            {latest.version}
          </b>
          <p>
            {label(latest.stage)} · {latest.nextFollowUpOn} · {latest.lastNote}
          </p>
          <p>
            {t("你的草稿", "Your draft")} · {watch("note")}
          </p>
          <Button
            variant="outline"
            onClick={() => {
              apply(conflict!);
              set("");
            }}
          >
            {t("放弃草稿", "Discard draft")}
          </Button>
        </div>
      )}
      {canWriteCustomers(user) && (adding || (c && c.stage !== "won")) && (
        <form className="grid gap-4 my-5" noValidate onSubmit={save}>
          {adding ? (
            <>
              <label>
                {t("客户名称", "Customer")}
                <Input
                  {...register("name")}
                  autoFocus
                  placeholder="Baltic Trade Co."
                />
                {err("name")}
              </label>
              {user.role === "admin" && (
                <label>
                  {t("负责人", "Owner")}
                  <Controller
                    control={control}
                    name="ownerId"
                    defaultValue=""
                    render={({ field }) => (
                      <Select
                        value={field.value}
                        onValueChange={field.onChange}
                      >
                        <SelectTrigger
                          ref={field.ref}
                          aria-label={t("负责人", "Owner")}
                        >
                          <SelectValue>
                            {list.owners.find((u) => u.id === field.value)
                              ?.displayName ?? "—"}
                          </SelectValue>
                        </SelectTrigger>
                        <SelectContent container={dialog}>
                          <SelectItem value="">—</SelectItem>
                          {list.owners.map((u) => (
                            <SelectItem key={u.id} value={u.id}>
                              {u.displayName}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    )}
                  />
                  {err("ownerId")}
                </label>
              )}
            </>
          ) : (
            <>
              <b>{t("记录本次跟进", "Log follow-up")}</b>
              <label>
                {t("沟通内容", "Notes")}
                <textarea
                  rows={3}
                  {...register("note")}
                  placeholder={t(
                    "例如，客户要求周五前确认交期",
                    "Confirm lead time by Friday",
                  )}
                />
                {err("note")}
              </label>
              <label>
                {t("推进阶段", "Stage")}
                <Controller
                  control={control}
                  name="stage"
                  render={({ field }) => (
                    <Select value={field.value} onValueChange={field.onChange}>
                      <SelectTrigger
                        ref={field.ref}
                        aria-label={t("推进阶段", "Stage")}
                      >
                        <SelectValue>{label(field.value)}</SelectValue>
                      </SelectTrigger>
                      <SelectContent container={dialog}>
                        {stages.map((s, i) => (
                          <SelectItem
                            key={s}
                            value={s}
                            disabled={i < stages.indexOf((latest ?? c)!.stage)}
                          >
                            {label(s)}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  )}
                />
                {err("stage")}
              </label>
            </>
          )}
          <label>
            {t("下次联系", "Next follow-up")}
            <Input
              type="date"
              {...register("nextFollowUpOn")}
              disabled={stage === "won"}
            />
            {err("nextFollowUpOn")}
          </label>
          <Button
            disabled={isSubmitting || uncertain || latest?.stage === "won"}
          >
            {adding
              ? t("创建", "Create")
              : latest
                ? t("基于最新版重提", "Submit on latest")
                : t("保存跟进", "Save follow-up")}
          </Button>
        </form>
      )}
      {data && (
        <section className="border-t pt-4">
          <b>{t("跟进记录", "Activity history")}</b>
          {data.items.map((item) => (
            <div key={item.id} className="border-l pl-3 my-4 grid gap-1">
              <small className="text-muted-foreground">
                {item.actorName} · {label(item.stage)} ·{" "}
                {new Date(item.createdAt).toLocaleString()}
              </small>
              <p className="whitespace-pre-wrap">{item.note}</p>
              <small>
                {t("下次联系", "Next")} · {item.nextFollowUpOn ?? label("won")}
              </small>
            </div>
          ))}
          {data.nextCursor && (
            <Button
              variant="outline"
              onClick={async () => {
                const more = await api<Detail>(
                  path + "/follow-ups?cursor=" + data.nextCursor,
                );
                show({
                  ...data,
                  items: [...data.items, ...more.items],
                  nextCursor: more.nextCursor,
                });
              }}
            >
              {t("更早记录", "Older entries")}
            </Button>
          )}
        </section>
      )}
    </dialog>
  );
}
