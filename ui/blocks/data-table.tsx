import type { ComponentProps, ReactNode } from "react";
import { Button } from "../components/button";
import { Input } from "../components/input";

type Column =
  | string
  | {
      id: string;
      label: string;
      sort?: "ascending" | "descending" | "none";
      onSort?: () => void;
    };
type PageAction = { label: string; onClick: () => void };

// Rows can come from server cursors, a table model, or local arrays.
export function DataTable({
  columns,
  rows,
  rowProps,
  search,
  filters,
  empty,
  pagination,
  busy,
  className = "",
}: {
  columns: Column[];
  rows: ReactNode[][];
  rowProps?: (index: number) => ComponentProps<"tr">;
  search?: {
    id?: string;
    value: string;
    placeholder: string;
    onChange: (value: string) => void;
  };
  filters?: ReactNode;
  empty: ReactNode;
  busy?: boolean;
  className?: string;
  pagination?: {
    summary: ReactNode;
    previous?: PageAction;
    next?: PageAction;
    detail?: ReactNode;
  };
}) {
  const headers = columns.map((col) =>
    typeof col === "string" ? { id: col, label: col } : col,
  );
  return (
    <>
      {(search || filters) && (
        <div className="flex gap-2 items-center flex-wrap min-w-0">
          {search && (
            <Input
              type="search"
              id={search.id}
              className="flex-1 basis-48 max-w-sm"
              aria-label={search.placeholder}
              placeholder={search.placeholder}
              value={search.value}
              onChange={(e) => search.onChange(e.target.value)}
            />
          )}
          {filters}
        </div>
      )}
      <div className="border min-w-0" aria-busy={busy}>
        <div className="overflow-x-auto">
          <table className={"w-full text-left " + className}>
            <thead className="border-b">
              <tr>
                {headers.map(({ id, label, sort, onSort }) => (
                  <th scope="col" key={id} data-col={id} aria-sort={sort}>
                    {onSort ? (
                      <Button
                        size="xs"
                        variant="ghost"
                        className="px-0!"
                        onClick={onSort}
                      >
                        {label}
                        {sort === "descending"
                          ? " ↓"
                          : sort === "ascending"
                            ? " ↑"
                            : ""}
                      </Button>
                    ) : (
                      label
                    )}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map((cells, index) => {
                const { key, ...props } = rowProps?.(index) ?? {};
                return (
                  <tr key={key ?? index} {...props}>
                    {cells.map((value, i) => (
                      <td
                        key={headers[i].id}
                        data-label={headers[i].label}
                        data-col={headers[i].id}
                      >
                        {value}
                      </td>
                    ))}
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
        {!rows.length && (
          <div className="text-center p-8" role="status">
            {empty}
          </div>
        )}
        {pagination && (
          <footer className="p-3 flex flex-wrap gap-2 items-center justify-between text-xs text-muted-foreground border-t">
            {pagination.summary}
            {pagination.previous && (
              <Button
                size="sm"
                variant="outline"
                onClick={pagination.previous.onClick}
              >
                {pagination.previous.label}
              </Button>
            )}
            {pagination.next && (
              <Button
                size="sm"
                variant="outline"
                onClick={pagination.next.onClick}
              >
                {pagination.next.label}
              </Button>
            )}
            {pagination.detail}
          </footer>
        )}
      </div>
    </>
  );
}
