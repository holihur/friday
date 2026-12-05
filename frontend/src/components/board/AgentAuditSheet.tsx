import { useEffect, useMemo, useState } from "react"
import { useTranslation } from "react-i18next"
import { useQuery } from "@tanstack/react-query"
import { AlertTriangle, Bot, CheckCircle2, Loader2, MessageSquare, ShieldCheck, UserRound, Wrench, X } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Sheet, SheetContent, SheetDescription, SheetTitle } from "@/components/ui/sheet"
import { api } from "@/lib/api"
import { cn, formatDateTime, timeAgo } from "@/lib/utils"
import type { AgentActionRecord, AgentAuditPayload, AgentConversation, AgentMessageRecord } from "@/lib/types"

const roleIcon = {
  user: UserRound,
  assistant: Bot,
  tool: Wrench,
  error: AlertTriangle,
}

export function AgentAuditSheet({
  boardId,
  open,
  onOpenChange,
}: {
  boardId: string
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const { t } = useTranslation()
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const { data: listData, isLoading } = useQuery({
    queryKey: ["agent-conversations", boardId],
    queryFn: () => api.get<{ conversations: AgentConversation[] }>(`/boards/${boardId}/agent-conversations`),
    enabled: open,
  })
  const conversations = listData?.conversations ?? []

  useEffect(() => {
    if (!open) return
    if (conversations.length === 0) {
      setSelectedId(null)
      return
    }
    if (!selectedId || !conversations.some((conversation) => conversation.id === selectedId)) {
      setSelectedId(conversations[0].id)
    }
  }, [conversations, open, selectedId])

  const { data: detail, isLoading: detailLoading } = useQuery({
    queryKey: ["agent-conversation", selectedId],
    queryFn: () => api.get<AgentAuditPayload>(`/agent/conversations/${selectedId}`),
    enabled: open && Boolean(selectedId),
  })

  const actions = useMemo(() => {
    const map = new Map<string, AgentActionRecord>()
    for (const action of detail?.actions ?? []) map.set(action.id, action)
    return map
  }, [detail?.actions])

  const selected = conversations.find((conversation) => conversation.id === selectedId)

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent className="w-full sm:max-w-5xl">
        <SheetTitle className="sr-only">{t("AI audit")}</SheetTitle>
        <SheetDescription className="sr-only">
          {t("Read-only audit log of Friday AI conversations and proposed actions.")}
        </SheetDescription>
        <div className="flex items-center gap-2.5 border-b border-border px-5 pb-4 pr-12 pt-5">
          <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-primary/10 text-primary">
            <ShieldCheck className="h-4 w-4" />
          </div>
          <div>
            <h2 className="text-sm font-extrabold">{t("AI audit")}</h2>
            <p className="text-[11px] text-muted-foreground">
              {t("Read-only audit log of Friday AI conversations and proposed actions.")}
            </p>
          </div>
          <Badge variant="secondary" className="ml-auto">
            {conversations.length} {t("conversations")}
          </Badge>
        </div>

        <div className="grid min-h-0 flex-1 grid-cols-1 md:grid-cols-[280px_minmax(0,1fr)]">
          <div className="min-h-0 overflow-y-auto border-b border-border scrollbar-thin md:border-b-0 md:border-r">
            {isLoading ? (
              <div className="flex items-center justify-center py-12 text-muted-foreground">
                <Loader2 className="h-5 w-5 animate-spin" />
              </div>
            ) : conversations.length === 0 ? (
              <p className="px-4 py-12 text-center text-xs text-muted-foreground">{t("No agent conversations yet.")}</p>
            ) : (
              conversations.map((conversation) => (
                <button
                  key={conversation.id}
                  onClick={() => setSelectedId(conversation.id)}
                  className={cn(
                    "block w-full border-b border-border/60 px-4 py-3 text-left transition last:border-b-0 hover:bg-accent/60",
                    selectedId === conversation.id && "bg-primary/[0.06]",
                  )}
                >
                  <p className="truncate text-xs font-bold">{conversation.title || t("Untitled conversation")}</p>
                  <p className="mt-1 truncate text-[10px] text-muted-foreground">
                    {conversation.userName} · {conversation.messageCount} {t("messages")}
                  </p>
                  <p className="mt-0.5 text-[10px] text-muted-foreground/70">{timeAgo(conversation.updatedAt)}</p>
                </button>
              ))
            )}
          </div>

          <div className="min-h-0 overflow-y-auto scrollbar-thin">
            {!selectedId ? (
              <div className="flex h-full items-center justify-center px-6 text-center text-xs text-muted-foreground">
                {t("Select a conversation to review.")}
              </div>
            ) : detailLoading ? (
              <div className="flex items-center justify-center py-16 text-muted-foreground">
                <Loader2 className="h-5 w-5 animate-spin" />
              </div>
            ) : (
              <div className="space-y-4 p-5">
                {selected && (
                  <div className="rounded-xl border border-border bg-muted/20 p-3">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-xs font-bold">{selected.userName}</span>
                      <span className="text-[10px] text-muted-foreground">{selected.userEmail}</span>
                      <span className="text-[10px] text-muted-foreground">· {formatDateTime(selected.createdAt)}</span>
                      <span className="ml-auto text-[10px] text-muted-foreground">{selected.model}</span>
                    </div>
                    {selected.systemPrompt && (
                      <details className="mt-2">
                        <summary className="cursor-pointer text-[10px] font-semibold text-muted-foreground">
                          {t("System prompt")}
                        </summary>
                        <pre className="mt-1 max-h-40 overflow-auto whitespace-pre-wrap text-[10px] text-muted-foreground">
                          {selected.systemPrompt}
                        </pre>
                      </details>
                    )}
                    {selected.lastError && (
                      <p className="mt-2 rounded bg-destructive/10 px-2 py-1 text-[10px] text-destructive">{selected.lastError}</p>
                    )}
                  </div>
                )}

                {(detail?.messages ?? []).map((message) => (
                  <AuditMessage key={message.id} message={message} actions={actions} />
                ))}
              </div>
            )}
          </div>
        </div>
      </SheetContent>
    </Sheet>
  )
}

function AuditMessage({
  message,
  actions,
}: {
  message: AgentMessageRecord
  actions: Map<string, AgentActionRecord>
}) {
  const { t } = useTranslation()
  const Icon = roleIcon[message.role as keyof typeof roleIcon] ?? MessageSquare
  const tone =
    message.role === "error"
      ? "border-destructive/30 bg-destructive/5"
      : message.role === "tool"
        ? "border-border bg-muted/20"
        : "border-border bg-card"

  return (
    <div className={cn("rounded-xl border p-3", tone)}>
      <div className="flex items-center gap-1.5">
        <Icon className="h-3.5 w-3.5 text-muted-foreground" />
        <span className="text-[10px] font-bold uppercase tracking-wide text-muted-foreground">
          {t(message.role)}
        </span>
        <span className="ml-auto text-[10px] text-muted-foreground/70">{formatDateTime(message.createdAt)}</span>
      </div>
      {message.content && (
        <p className="mt-1.5 whitespace-pre-wrap text-xs leading-relaxed">{message.content}</p>
      )}
      {message.toolCalls && message.toolCalls.length > 0 && (
        <div className="mt-2 space-y-1">
          {message.toolCalls.map((call) => (
            <details key={call.id} className="rounded-lg bg-background/70 px-2 py-1">
              <summary className="cursor-pointer text-[10px] font-semibold text-muted-foreground">
                {t("Tool call")}: {call.name}
              </summary>
              <pre className="mt-1 max-h-40 overflow-auto whitespace-pre-wrap text-[10px] text-muted-foreground">
                {call.arguments}
              </pre>
            </details>
          ))}
        </div>
      )}
      {message.actionIds && message.actionIds.length > 0 && (
        <div className="mt-2 space-y-1">
          {message.actionIds.map((id) => {
            const action = actions.get(id)
            if (!action) return null
            return (
              <div key={id} className="flex flex-wrap items-center gap-2 rounded-lg border border-primary/20 bg-primary/[0.03] px-2 py-1.5">
                <span className="text-[10px] font-semibold">{action.summary}</span>
                <ActionStatus status={action.status} />
                {action.error && <span className="text-[10px] text-destructive">{action.error}</span>}
              </div>
            )
          })}
        </div>
      )}
      {(message.promptTokens || message.completionTokens) ? (
        <p className="mt-1.5 text-[10px] text-muted-foreground/70">
          {t("Tokens")}: {message.promptTokens ?? 0} + {message.completionTokens ?? 0}
        </p>
      ) : null}
    </div>
  )
}

function ActionStatus({ status }: { status: string }) {
  const { t } = useTranslation()
  if (status === "executed") {
    return (
      <Badge variant="success" className="gap-1">
        <CheckCircle2 className="h-2.5 w-2.5" /> {t("Applied")}
      </Badge>
    )
  }
  if (status === "rejected") {
    return (
      <Badge variant="muted" className="gap-1">
        <X className="h-2.5 w-2.5" /> {t("Rejected")}
      </Badge>
    )
  }
  if (status === "failed") {
    return (
      <Badge variant="destructive" className="gap-1">
        <AlertTriangle className="h-2.5 w-2.5" /> {t("Failed")}
      </Badge>
    )
  }
  return (
    <Badge variant="info" className="gap-1">
      <Loader2 className="h-2.5 w-2.5" /> {t("Pending")}
    </Badge>
  )
}
