import { Routes, Route, Navigate } from 'react-router-dom'
import { useAuth } from './auth/AuthContext'
import { LoginPage } from './pages/LoginPage'
import { HomePage } from './pages/HomePage'
import { Dashboard } from './pages/Dashboard'
import { ServerList } from './pages/ServerList'
import { ConnectionManager } from './pages/ConnectionManager'
import { OrgList } from './pages/OrgList'
import { UserList } from './pages/UserList'
import { AlertsPage } from './pages/AlertsPage'
import { LogsPage } from './pages/LogsPage'
import { RCAPage } from './pages/RCAPage'
import { SettingsPage } from './pages/SettingsPage'
import { DocsPage } from './pages/DocsPage'
import { AIPage } from './pages/AIPage'
import { AIAskPage } from './pages/AIAskPage'
import { AIInsightPage } from './pages/AIInsightPage'
import { AISearchPage } from './pages/AISearchPage'
import { TopologyPage } from './pages/TopologyPage'
import { InteractiveKBDashboard } from './pages/InteractiveKBDashboard'
import { KBViewerPage } from './pages/KBViewerPage'
import { ArchitectureExplorer } from './pages/ArchitectureExplorer'
import { AgentExplorerPage } from './pages/AgentExplorerPage'
import { FAQPage } from './pages/FAQPage'
import { TerminologyPage } from './pages/TerminologyPage'
import { TroubleshootingPage } from './pages/TroubleshootingPage'
import { ExecCommandCenter } from './pages/ExecCommandCenter'
import { CommandCenter } from './pages/CommandCenter'
import { DiagnosticsPage } from './pages/DiagnosticsPage'
import { Pm2Page } from './pages/Pm2Page'
import { OperationsCenter } from './pages/OperationsCenter'
import { MarketplacePage } from './pages/MarketplacePage'
import { BlueprintPage } from './pages/BlueprintPage'
import { AICopilotPage } from './pages/AICopilotPage'
import { AgentInstallPage } from './pages/AgentInstallPage'
import { KnowledgeGraphPage } from './pages/KnowledgeGraphPage'
import { AutomationPage } from './pages/AutomationPage'
import { GuardianPage } from './pages/GuardianPage'
import { AppShell } from './components/layout/AppShell'

function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated } = useAuth()
  if (!isAuthenticated) return <Navigate to="/login" replace />
  return <>{children}</>
}

function Layout({ children }: { children: React.ReactNode }) {
  return <ProtectedRoute><AppShell>{children}</AppShell></ProtectedRoute>
}

function AppRoutes() {
  const { isAuthenticated } = useAuth()
  return (
    <Routes>
      {/* Public — landing page, no sidebar, no auth required */}
      <Route path="/" element={isAuthenticated ? <Navigate to="/dashboard" replace /> : <HomePage />} />

      {/* Public — login, redirects to dashboard if already authenticated */}
      <Route path="/login" element={isAuthenticated ? <Navigate to="/dashboard" replace /> : <LoginPage />} />

      {/* Protected — all dashboard/sidebar routes */}
      <Route path="/dashboard" element={<Layout><Dashboard /></Layout>} />
      <Route path="/ai" element={<Layout><AIPage /></Layout>} />
      <Route path="/ai-ask" element={<Layout><AIAskPage /></Layout>} />
      <Route path="/ai-insight" element={<Layout><AIInsightPage /></Layout>} />
      <Route path="/ai-search" element={<Layout><AISearchPage /></Layout>} />
      <Route path="/topology" element={<Layout><TopologyPage /></Layout>} />
      <Route path="/servers" element={<Layout><ServerList /></Layout>} />
      <Route path="/connections" element={<Layout><ConnectionManager /></Layout>} />
      <Route path="/organizations" element={<Layout><OrgList /></Layout>} />
      <Route path="/users" element={<Layout><UserList /></Layout>} />
      <Route path="/alerts" element={<Layout><AlertsPage /></Layout>} />
      <Route path="/logs" element={<Layout><LogsPage /></Layout>} />
      <Route path="/rca" element={<Layout><RCAPage /></Layout>} />
      <Route path="/docs" element={<Layout><DocsPage /></Layout>} />
      <Route path="/settings" element={<Layout><SettingsPage /></Layout>} />
      <Route path="/kb-dashboard" element={<Layout><InteractiveKBDashboard /></Layout>} />
      <Route path="/knowledge-base" element={<Layout><KBViewerPage /></Layout>} />
      <Route path="/architecture" element={<Layout><ArchitectureExplorer /></Layout>} />
      <Route path="/agent-explorer" element={<Layout><AgentExplorerPage /></Layout>} />
      <Route path="/faq" element={<Layout><FAQPage /></Layout>} />
      <Route path="/terminology" element={<Layout><TerminologyPage /></Layout>} />
      <Route path="/troubleshooting" element={<Layout><TroubleshootingPage /></Layout>} />
      <Route path="/setup" element={<Layout><AgentInstallPage /></Layout>} />
      <Route path="/exec-cc" element={<Layout><ExecCommandCenter /></Layout>} />
      <Route path="/command-center" element={<Layout><CommandCenter /></Layout>} />
      <Route path="/diagnostics" element={<Layout><DiagnosticsPage /></Layout>} />
      <Route path="/pm2" element={<Layout><Pm2Page /></Layout>} />
      <Route path="/operations" element={<Layout><OperationsCenter /></Layout>} />
      <Route path="/marketplace" element={<Layout><MarketplacePage /></Layout>} />
      <Route path="/blueprints" element={<Layout><BlueprintPage /></Layout>} />
      <Route path="/ai-copilot" element={<Layout><AICopilotPage /></Layout>} />
      <Route path="/knowledge-graph" element={<Layout><KnowledgeGraphPage /></Layout>} />
      <Route path="/automation" element={<Layout><AutomationPage /></Layout>} />
      <Route path="/guardian" element={<Layout><GuardianPage /></Layout>} />

      {/* Catch-all → landing for guests, dashboard for authenticated */}
      <Route path="*" element={<Navigate to={isAuthenticated ? "/dashboard" : "/"} replace />} />
    </Routes>
  )
}

export default function App() { return <AppRoutes /> }
