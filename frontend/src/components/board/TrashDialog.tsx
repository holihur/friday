import { useTranslation } from "react-i18next"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { Loader2, RotateCcw, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { EmptyState } from "@/components/EmptyState"
import { api } from "@/lib/api"
import { timeAgo } from "@/lib/utils"
import type { Column, Group, Item } from "@/lib/types"

export function TrashDialog({
  boardId,
  open,
  onOpenChange,
  onRestore,
  version,
}: {
  boardId: string
  open: boolean
  onOpenChange: (open: boolean) => void
  onRestore: (payload: { itemIds?: string[]; groupIds?: string[]; columnIds?: string[]; version?: number }) => Promise<unknown>
  version: number
}) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const { data, isLoading } = useQuery({
    queryKey: ["trash", boardId],
    queryFn: () => api.get<{ items: Item[]; groups: Group[]; columns: Column[] }>(`/boards/${boardId}/trash`),
    enabled: open,
  })
  const items = data?.items ?? []
  const groups = data?.groups ?? []
  const columns = data?.columns ?? []

  async function restore(payload: { itemIds?: string[]; groupIds?: string[]; columnIds?: string[]; version?: number }) {
    await onRestore(payload)
    await queryClient.invalidateQueries({ queryKey: ["trash", boardId] })
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-xl">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <Trash2 className="h-4 w-4" /> {t("Recently deleted")}
          </DialogTitle>
          <DialogDescription>{t("Restore deleted items and groups. Everything stays here until you restore it.")}</DialogDescription>
        </DialogHeader>
        <div className="max-h-[55vh] space-y-4 overflow-y-auto pr-1 scrollbar-thin">
          {isLoading ? (
            <div className="flex items-center justify-center py-10 text-muted-foreground">
              <Loader2 className="h-5 w-5 animate-spin" />
            </div>
          ) : items.length === 0 && groups.length === 0 && columns.length === 0 ? (
            <div className="rounded-xl border border-dashed border-border">
              <EmptyState icon={Trash2} title={t("Trash is empty")} description={t("Deleted items will appear here so you can restore them.")} />
            </div>
          ) : (
            <>
              {groups.length > 0 && (
                <section>
                  <h3 className="mb-1.5 text-[11px] font-bold uppercase tracking-wide text-muted-foreground">{t("Groups")}</h3>
                  <div className="overflow-hidden rounded-xl border border-border">
                    {groups.map((group) => {
                      const groupItems = items.filter((item) => item.groupId === group.id)
                      return (
                        <div key={group.id} className="flex items-center gap-2 border-b border-border px-3 py-2 last:border-b-0">
                          <span className="h-2.5 w-2.5 rounded-full" style={{ backgroundColor: group.color }} />
                          <div className="min-w-0 flex-1">
                            <p className="truncate text-xs font-semibold">{t(group.title)}</p>
                            <p className="text-[10px] text-muted-foreground">
                              {groupItems.length} {t("items")} · {group.deletedAt ? timeAgo(group.deletedAt) : ""}
                            </p>
                          </div>
                          <Button
                            variant="outline"
                            size="sm"
                            className="h-7 text-[11px]"
                            onClick={() => void restore({ groupIds: [group.id], itemIds: groupItems.map((item) => item.id) })}
                          >
                            <RotateCcw className="h-3 w-3" /> {t("Restore")}
                          </Button>
                        </div>
                      )
                    })}
                  </div>
                </section>
              )}
              {columns.length > 0 && (
                <section>
                  <h3 className="mb-1.5 text-[11px] font-bold uppercase tracking-wide text-muted-foreground">{t("Columns")}</h3>
                  <div className="overflow-hidden rounded-xl border border-border">
                    {columns.map((column) => (
                      <div key={column.id} className="flex items-center gap-2 border-b border-border px-3 py-2 last:border-b-0">
                        <div className="min-w-0 flex-1">
                          <p className="truncate text-xs font-semibold">{t(column.title)}</p>
                          <p className="text-[10px] capitalize text-muted-foreground">{t(column.type)}</p>
                        </div>
                        <Button
                          variant="outline"
                          size="sm"
                          className="h-7 text-[11px]"
                          onClick={() => void restore({ columnIds: [column.id], version })}
                        >
                          <RotateCcw className="h-3 w-3" /> {t("Restore")}
                        </Button>
                      </div>
                    ))}
                  </div>
                </section>
              )}
              {items.length > 0 && (
                <section>
                  <h3 className="mb-1.5 text-[11px] font-bold uppercase tracking-wide text-muted-foreground">{t("Items")}</h3>
                  <div className="overflow-hidden rounded-xl border border-border">
                    {items.map((item) => (
                      <div key={item.id} className="flex items-center gap-2 border-b border-border px-3 py-2 last:border-b-0">
                        <div className="min-w-0 flex-1">
                          <p className="truncate text-xs font-semibold">{item.name}</p>
                          <p className="text-[10px] text-muted-foreground">{item.deletedAt ? timeAgo(item.deletedAt) : ""}</p>
                        </div>
                        <Button
                          variant="outline"
                          size="sm"
                          className="h-7 text-[11px]"
                          onClick={() => void restore({ itemIds: [item.id] })}
                        >
                          <RotateCcw className="h-3 w-3" /> {t("Restore")}
                        </Button>
                      </div>
                    ))}
                  </div>
                </section>
              )}
            </>
          )}
        </div>
      </DialogContent>
    </Dialog>
  )
}
