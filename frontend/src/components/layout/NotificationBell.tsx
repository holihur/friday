import { useState } from "react"
import { useTranslation } from "react-i18next"
import { useNavigate } from "react-router-dom"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { Bell, CheckCheck } from "lucide-react"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { UserAvatar } from "@/components/UserAvatar"
import { api } from "@/lib/api"
import { cn, timeAgo } from "@/lib/utils"
import type { Notification, NotificationsPayload } from "@/lib/types"

function notificationText(t: (key: string, options?: Record<string, unknown>) => string, notification: Notification) {
  const actor = notification.actorName || t("Someone")
  const item = notification.itemName || t("an item")
  if (notification.type === "mentioned") return t("{{actor}} mentioned you in {{item}}", { actor, item })
  if (notification.type === "assigned") return t("{{actor}} assigned you to {{item}}", { actor, item })
  if (notification.type === "due") {
    const date = notification.body || ""
    const due = date ? new Date(`${date}T00:00:00`) : null
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    if (due && due < today) return t("{{item}} is overdue ({{date}})", { item, date })
    return t("{{item}} is due {{date}}", { item, date })
  }
  return t("{{actor}} updated {{item}}", { actor, item })
}

export function NotificationBell() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [open, setOpen] = useState(false)
  const { data } = useQuery({
    queryKey: ["notifications"],
    queryFn: () => api.get<NotificationsPayload>("/notifications"),
    refetchInterval: 30_000,
    staleTime: 10_000,
  })
  const notifications = data?.notifications ?? []
  const unread = data?.unreadCount ?? 0

  async function markRead(ids: string[]) {
    await api.post("/notifications/read", { ids })
    await queryClient.invalidateQueries({ queryKey: ["notifications"] })
  }

  async function openNotification(notification: Notification) {
    setOpen(false)
    if (!notification.read) void markRead([notification.id])
    if (notification.boardId) {
      const query = notification.itemId ? `?item=${notification.itemId}` : ""
      navigate(`/boards/${notification.boardId}${query}`)
    }
  }

  return (
    <DropdownMenu open={open} onOpenChange={setOpen}>
      <DropdownMenuTrigger asChild>
        <button
          className="relative rounded-md p-2 text-muted-foreground transition hover:bg-accent hover:text-foreground"
          title={t("Notifications")}
          aria-label={t("Notifications")}
        >
          <Bell className="h-4 w-4" />
          {unread > 0 && (
            <span className="absolute right-1 top-1 flex h-3.5 min-w-3.5 items-center justify-center rounded-full bg-destructive px-0.5 text-[9px] font-bold leading-none text-white">
              {unread > 9 ? "9+" : unread}
            </span>
          )}
        </button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-80 p-0">
        <div className="flex items-center justify-between border-b border-border px-3 py-2">
          <span className="text-xs font-bold">{t("Notifications")}</span>
          {unread > 0 && (
            <button
              onClick={() => void markRead([])}
              className="flex items-center gap-1 rounded px-1.5 py-0.5 text-[10px] font-semibold text-primary hover:bg-primary/10"
            >
              <CheckCheck className="h-3 w-3" /> {t("Mark all read")}
            </button>
          )}
        </div>
        <div className="max-h-96 overflow-y-auto scrollbar-thin">
          {notifications.length === 0 ? (
            <p className="px-3 py-8 text-center text-xs text-muted-foreground">{t("You're all caught up")}</p>
          ) : (
            notifications.map((notification) => (
              <button
                key={notification.id}
                onClick={() => void openNotification(notification)}
                className={cn(
                  "flex w-full items-start gap-2 border-b border-border/60 px-3 py-2.5 text-left transition last:border-b-0 hover:bg-accent/60",
                  !notification.read && "bg-primary/[0.04]",
                )}
              >
                <UserAvatar
                  user={{ name: notification.actorName ?? "", avatarColor: notification.actorColor ?? "#6161ff" }}
                  size="sm"
                />
                <div className="min-w-0 flex-1">
                  <p className="text-[11px] leading-snug">
                    {notificationText(t, notification)}
                  </p>
                  <p className="mt-0.5 flex items-center gap-1 text-[10px] text-muted-foreground">
                    {notification.boardName} · {timeAgo(notification.createdAt)}
                  </p>
                </div>
                {!notification.read && <span className="mt-1 h-1.5 w-1.5 shrink-0 rounded-full bg-primary" />}
              </button>
            ))
          )}
        </div>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
