import { useEffect, useMemo, useState } from "react"
import { useTranslation } from "react-i18next"
import { Link, useNavigate } from "react-router-dom"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ArrowRight, CalendarDays, CheckCircle2, CircleDot, ListTodo, Pencil, Search, Sparkles } from "lucide-react"
import { EmptyState } from "@/components/EmptyState"
import { StatusChip } from "@/components/StatusChip"
import { UserAvatar } from "@/components/UserAvatar"
import { Button } from "@/components/ui/button"
import { toast } from "sonner"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { api } from "@/lib/api"
import { useWorkspace } from "@/lib/workspace"
import { assignees, isItemDone, itemDue, itemPriority, itemStatus } from "@/lib/board-utils"
import { cn, dueTone, formatDateValue, pluralize } from "@/lib/utils"
import type { BoardItem, User } from "@/lib/types"

type Filter = "all" | "active" | "done"

export default function MyWorkPage() {
  const navigate = useNavigate()
  const { workspace } = useWorkspace()
  const { t } = useTranslation()
  const [filter, setFilter] = useState<Filter>("all")
  const [query, setQuery] = useState("")
  const [limit, setLimit] = useState(50)
  const { data, isLoading } = useQuery({
    queryKey: ["my-items", workspace?.id, limit],
    queryFn: () => api.get<{ items: BoardItem[]; total: number }>(`/my-items?workspaceId=${workspace?.id}&limit=${limit}`),
    enabled: Boolean(workspace),
  })
  const { data: usersData } = useQuery({
    queryKey: ["users", workspace?.id],
    queryFn: () => api.get<{ users: User[] }>(`/users?workspaceId=${workspace?.id}`),
    enabled: Boolean(workspace),
    staleTime: 60_000,
  })
  const queryClient = useQueryClient()
  const renameItem = useMutation({
    mutationFn: ({ id, name }: { id: string; name: string }) =>
      api.patch<{ item: BoardItem }>(`/items/${id}`, { name }),
    onMutate: async ({ id, name }) => {
      const key = ["my-items", workspace?.id]
      await queryClient.cancelQueries({ queryKey: key })
      const previous = queryClient.getQueriesData<{ items: BoardItem[]; total?: number }>({ queryKey: key })
      queryClient.setQueriesData<{ items: BoardItem[]; total?: number }>({ queryKey: key }, (old) =>
        old ? { ...old, items: old.items.map((item) => (item.id === id ? { ...item, name } : item)) } : old,
      )
      return { previous }
    },
    onError: (err, _vars, context) => {
      for (const [key, value] of context?.previous ?? []) {
        queryClient.setQueryData(key, value)
      }
      toast.error(err instanceof Error ? err.message : t("Could not update item"))
    },
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: ["my-items"] })
      void queryClient.invalidateQueries({ queryKey: ["dashboard"] })
    },
  })
  const users = usersData?.users ?? []
  const items = data?.items ?? []
  const total = data?.total ?? items.length

  const counts = useMemo(() => {
    let active = 0
    let done = 0
    for (const item of items) {
      if (isItemDone(item.boardColumns, item.values)) done++
      else active++
    }
    return { all: items.length, active, done }
  }, [items])

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return items.filter((item) => {
      const done = isItemDone(item.boardColumns, item.values)
      if (filter === "active" && done) return false
      if (filter === "done" && !done) return false
      if (q && !item.name.toLowerCase().includes(q) && !item.boardName.toLowerCase().includes(q)) return false
      return true
    })
  }, [items, filter, query])

  const grouped = useMemo(() => {
    const map = new Map<string, { name: string; color: string; icon: string; items: BoardItem[] }>()
    for (const item of filtered) {
      const entry = map.get(item.boardId) ?? { name: item.boardName, color: item.boardColor, icon: item.boardIcon, items: [] }
      entry.items.push(item)
      map.set(item.boardId, entry)
    }
    return Array.from(map.entries())
  }, [filtered])

  const filters: Array<{ id: Filter; label: string; count: number; icon: typeof ListTodo }> = [
    { id: "all", label: t("All"), count: counts.all, icon: ListTodo },
    { id: "active", label: t("Active"), count: counts.active, icon: CircleDot },
    { id: "done", label: t("Completed"), count: counts.done, icon: CheckCircle2 },
  ]

  return (
    <div className="mx-auto w-full max-w-5xl px-4 pb-16 pt-6 sm:px-6 lg:px-8">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <p className="text-[10px] font-bold uppercase tracking-[0.16em] text-primary">{t("Focus")}</p>
          <h1 className="mt-1 text-[28px] font-extrabold tracking-tight">{t("My work")}</h1>
          <p className="mt-1 text-sm text-muted-foreground">{t("Every item where you are the owner in")} {workspace?.name ?? t("this workspace")}.</p>
        </div>
        <Button variant="outline" asChild>
          <Link to="/">
            {t("Browse boards")} <ArrowRight />
          </Link>
        </Button>
      </div>

      <div className="mt-6 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-1 rounded-xl border border-border bg-card p-1">
          {filters.map((f) => {
            const Icon = f.icon
            return (
              <button
                key={f.id}
                onClick={() => setFilter(f.id)}
                className={cn(
                  "flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold transition",
                  filter === f.id ? "bg-primary/10 text-primary" : "text-muted-foreground hover:bg-accent hover:text-foreground",
                )}
              >
                <Icon className="h-3.5 w-3.5" />
                {f.label}
                <span className="rounded-[4px] bg-background/80 px-1.5 text-[10px] tabular-nums">{f.count}</span>
              </button>
            )
          })}
        </div>
        <div className="relative w-full sm:w-64">
          <Search className="absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
          <Input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t("Filter your work…")}
            className="h-8 pl-8 text-xs"
          />
        </div>
      </div>

      <div className="mt-5">
        {isLoading ? (
          <div className="space-y-3">
            <Skeleton className="h-20 rounded-2xl" />
            <Skeleton className="h-20 rounded-2xl" />
            <Skeleton className="h-20 rounded-2xl" />
          </div>
        ) : filtered.length === 0 ? (
          <div className="rounded-2xl border border-dashed border-border bg-card">
            <EmptyState
              icon={Sparkles}
              title={items.length === 0 ? t("No work assigned to you yet") : t("Nothing matches this filter")}
              description={
                items.length === 0
                  ? t("Open a board and add yourself as an owner on an item to see it here.")
                  : t("Try clearing the search or switching filters.")
              }
              action={
                items.length === 0 ? (
                  <Button asChild>
                    <Link to="/">{t("Go to boards")}</Link>
                  </Button>
                ) : undefined
              }
            />
          </div>
        ) : (
          <div className="space-y-6">
            {grouped.map(([boardId, group]) => (
              <section key={boardId}>
                <div className="mb-2 flex items-center gap-2 px-1">
                  <span
                    className="flex h-7 w-7 items-center justify-center rounded-lg text-sm"
                    style={{ backgroundColor: `${group.color}1f` }}
                  >
                    {group.icon}
                  </span>
                  <h2 className="text-sm font-bold">{group.name}</h2>
                  <span className="text-[11px] text-muted-foreground">{group.items.length === 1 ? t("{{count}} item", { count: group.items.length }) : t("{{count}} items", { count: group.items.length })}</span>
                  <Link to={`/boards/${boardId}`} className="ml-auto text-[11px] font-semibold text-primary hover:underline">
                    {t("Open board")}
                  </Link>
                </div>
                <div className="overflow-hidden rounded-2xl border border-border bg-card shadow-sm">
                  {group.items.map((item) => (
                    <MyWorkRow
                      key={item.id}
                      item={item}
                      users={users}
                      onOpen={() => navigate(`/boards/${item.boardId}?item=${item.id}`)}
                      onRename={(name) => renameItem.mutate({ id: item.id, name })}
                    />
                  ))}
                </div>
              </section>
            ))}
          </div>
        )}
        {!isLoading && filtered.length > 0 && items.length < total && (
          <div className="mt-5 flex items-center justify-center gap-3">
            <span className="text-[11px] text-muted-foreground">
              {t("Showing {{shown}} of {{total}}", { shown: items.length, total })}
            </span>
            <Button variant="outline" size="sm" onClick={() => setLimit((current) => Math.min(current + 50, 1000))}>
              {t("Load more")}
            </Button>
          </div>
        )}
      </div>
    </div>
  )
}

function MyWorkRow({
  item,
  users,
  onOpen,
  onRename,
}: {
  item: BoardItem
  users: User[]
  onOpen: () => void
  onRename: (name: string) => void
}) {
  const { t } = useTranslation()
  const [editing, setEditing] = useState(false)
  const [draft, setDraft] = useState(item.name)

  useEffect(() => {
    if (!editing) setDraft(item.name)
  }, [item.name, editing])

  function startEditing() {
    setDraft(item.name)
    setEditing(true)
  }

  function commit() {
    const next = draft.trim()
    setEditing(false)
    if (next && next !== item.name) onRename(next)
    else setDraft(item.name)
  }

  const status = itemStatus(item.boardColumns, item.values)
  const priority = itemPriority(item.boardColumns, item.values)
  const due = itemDue(item.boardColumns, item.values)
  const people = assignees(item.boardColumns, item.values, users)
  const tone = dueTone(due)
  const done = isItemDone(item.boardColumns, item.values)

  return (
    <div
      role="button"
      tabIndex={0}
      onClick={onOpen}
      onKeyDown={(e) => {
        if (e.target !== e.currentTarget) return
        if (e.key === "Enter" || e.key === " ") {
          e.preventDefault()
          onOpen()
        }
      }}
      className="group/row flex w-full cursor-pointer items-center gap-3 border-b border-border px-4 py-3 text-left transition last:border-0 hover:bg-accent/50 focus-visible:bg-accent/50 focus-visible:outline-none"
    >
      <span
        className={cn(
          "flex h-4 w-4 shrink-0 items-center justify-center rounded-full border",
          done ? "border-success bg-success text-white" : "border-border",
        )}
      >
        {done && <CheckCircle2 className="h-3 w-3" />}
      </span>
      <div className="min-w-0 flex-1">
        {editing ? (
          <input
            autoFocus
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            onFocus={(e) => e.currentTarget.select()}
            onBlur={commit}
            onClick={(e) => e.stopPropagation()}
            onKeyDown={(e) => {
              if (e.key === "Enter") commit()
              if (e.key === "Escape") {
                setDraft(item.name)
                setEditing(false)
              }
            }}
            className="w-full rounded-sm border border-primary/50 bg-background px-1.5 py-0.5 text-[13px] font-semibold outline-none ring-2 ring-primary/10"
          />
        ) : (
          <div className="flex items-center gap-1">
            <p className={cn("truncate text-[13px] font-semibold", done && "text-muted-foreground line-through")}>
              {item.name}
            </p>
            <button
              onClick={(e) => {
                e.stopPropagation()
                startEditing()
              }}
              className="shrink-0 rounded-sm p-0.5 text-muted-foreground/50 opacity-0 transition hover:bg-accent hover:text-foreground group-hover/row:opacity-100 focus-visible:opacity-100"
              title={t("Rename item")}
            >
              <Pencil className="h-3 w-3" />
            </button>
          </div>
        )}
        <div className="mt-0.5 flex items-center gap-2 text-[10px] text-muted-foreground">
          <span>{item.boardName}</span>
          {due && (
            <>
              <span>·</span>
              <span
                className={cn(
                  "flex items-center gap-0.5",
                  tone === "danger" && "font-semibold text-destructive",
                  tone === "warning" && "font-semibold text-amber-600 dark:text-warning",
                )}
              >
                <CalendarDays className="h-3 w-3" /> {formatDateValue(due)}
              </span>
            </>
          )}
        </div>
      </div>
      {priority && <StatusChip label={priority} compact className="hidden sm:inline-flex" />}
      <StatusChip label={status} compact className="w-24 justify-center" />
      {people[0] && <UserAvatar user={people[0]} size="xs" className="hidden sm:flex" />}
    </div>
  )
}
