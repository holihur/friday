import { lazy, Suspense, type ReactNode } from "react"
import { Navigate, Outlet, Route, Routes, useLocation } from "react-router-dom"
import { AppShell } from "@/components/layout/AppShell"
import { useAuth } from "@/lib/auth"
import { WorkspaceProvider } from "@/lib/workspace"
import { Loader2 } from "lucide-react"
const LoginPage = lazy(() => import("@/pages/LoginPage"))
const RegisterPage = lazy(() => import("@/pages/RegisterPage"))
const ForgotPasswordPage = lazy(() => import("@/pages/ForgotPasswordPage"))
const ResetPasswordPage = lazy(() => import("@/pages/ResetPasswordPage"))
const DashboardPage = lazy(() => import("@/pages/DashboardPage"))
const BoardPage = lazy(() => import("@/pages/BoardPage"))
const MyWorkPage = lazy(() => import("@/pages/MyWorkPage"))
const SettingsPage = lazy(() => import("@/pages/SettingsPage"))
const NotFoundPage = lazy(() => import("@/pages/NotFoundPage"))
const WorkspacePage = lazy(() => import("@/pages/WorkspacePage"))
const InvitePage = lazy(() => import("@/pages/InvitePage"))

function FullScreenLoader() {
  return (
    <div className="flex min-h-screen items-center justify-center bg-background">
      <div className="flex flex-col items-center gap-3 text-muted-foreground">
        <div className="flex h-12 w-12 items-center justify-center rounded-2xl bg-primary text-xl font-extrabold text-primary-foreground shadow-lg shadow-primary/25">
          F
        </div>
        <Loader2 className="h-5 w-5 animate-spin" />
      </div>
    </div>
  )
}

function ProtectedShell() {
  const { user, isLoading } = useAuth()
  const location = useLocation()
  if (isLoading) return <FullScreenLoader />
  if (!user) return <Navigate to="/login" replace state={{ from: location.pathname + location.search }} />
  return (
    <WorkspaceProvider>
      <AppShell>
        <Outlet />
      </AppShell>
    </WorkspaceProvider>
  )
}

function GuestOnly({ children }: { children: ReactNode }) {
  const { user, isLoading } = useAuth()
  const location = useLocation()
  const from = (location.state as { from?: string } | null)?.from
  if (isLoading) return <FullScreenLoader />
  if (user && !from) return <Navigate to="/" replace />
  return <>{children}</>
}

export default function App() {
  return (
    <Suspense fallback={<FullScreenLoader />}>
    <Routes>
      <Route
        path="/login"
        element={
          <GuestOnly>
            <LoginPage />
          </GuestOnly>
        }
      />
      <Route
        path="/register"
        element={
          <GuestOnly>
            <RegisterPage />
          </GuestOnly>
        }
      />
      <Route path="/forgot-password" element={<ForgotPasswordPage />} />
      <Route path="/reset-password" element={<ResetPasswordPage />} />
      <Route path="/invite/:token" element={<InvitePage />} />
      <Route element={<ProtectedShell />}>
        <Route index element={<DashboardPage />} />
        <Route path="boards/:boardId" element={<BoardPage />} />
        <Route path="my-work" element={<MyWorkPage />} />
        <Route path="settings" element={<SettingsPage />} />
        <Route path="workspace" element={<WorkspacePage />} />
      </Route>
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
    </Suspense>
  )
}
