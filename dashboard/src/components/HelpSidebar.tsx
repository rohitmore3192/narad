import { motion } from 'framer-motion'
import { HelpCircle, X, BookOpen, FileText, ExternalLink } from 'lucide-react'
import { useLocation } from 'react-router-dom'

interface HelpContent {
  title: string
  overview: string
  whenToUse: string
  bestPractices: string[]
  relatedDocs: { title: string; path: string }[]
  faqs: { q: string; a: string }[]
}

const pageHelp: Record<string, HelpContent> = {
  '/': {
    title: 'Narad Engine Home', overview: 'The home page provides a high-level overview of your entire Narad infrastructure. View system health scores, server status, active connections, and recent activity at a glance.',
    whenToUse: 'Use this page as your daily starting point. Check the health gauge, scan for active alerts, and use quick actions to navigate to detailed views.',
    bestPractices: ['Check the health score daily — investigate if it drops below 90', 'Use quick actions to jump to frequently used pages', 'Monitor the activity feed for unexpected events'],
    relatedDocs: [{ title: 'Getting Started Guide', path: '13_Help/GettingStarted.md' }, { title: 'Dashboard Specification', path: '08_UI_UX/Dashboard.md' }],
    faqs: [{ q: 'What does the health score mean?', a: 'The health score (0-100) aggregates server availability, connection health, and alert status. 90+ = healthy, 60-89 = degraded, < 60 = critical.' }, { q: 'How often does data refresh?', a: 'Server counts refresh every 10 seconds. Alerts update in real-time via WebSocket.' }],
  },
  '/servers': {
    title: 'Server Registry', overview: 'The Server Registry is the central inventory of all physical and virtual servers managed by Narad. Register, monitor, and manage servers with agent-based auto-discovery.',
    whenToUse: 'Use when adding new infrastructure, checking server health, viewing hardware inventory, or decommissioning servers.',
    bestPractices: ['Install the Narad Agent for automatic registration and health reporting', 'Tag servers by environment and role for easier filtering', 'Monitor the Last Seen timestamp to detect offline servers early'],
    relatedDocs: [{ title: 'Server Registry API', path: '07_APIs/APICatalog.md' }, { title: 'SRS Server Registry', path: '03_SRS/ServerRegistry.md' }],
    faqs: [{ q: 'How do I add a server?', a: 'Click Add Server and choose: Manual entry, Deploy Agent (auto-detect), or Import CSV for bulk addition.' }, { q: 'What statuses can a server have?', a: 'Online (healthy), Degraded (partial issues), Offline (unreachable), Maintenance (planned), Provisioning (setting up).' }],
  },
  '/connections': {
    title: 'Connection Manager', overview: 'Define, monitor, and manage all communication links between servers, services, and external systems. Supports 12 protocols including HTTP, gRPC, Kafka, FIX, and more.',
    whenToUse: 'Use when establishing new service-to-service connections, testing connectivity, managing connection templates, or troubleshooting communication issues.',
    bestPractices: ['Use connection templates for repeated patterns', 'Enable health checks on all production connections', 'Set appropriate timeouts and retry policies per protocol'],
    relatedDocs: [{ title: 'Connection Manager Design', path: '03_SRS/' }, { title: 'API Catalog', path: '07_APIs/APICatalog.md' }],
    faqs: [{ q: 'What protocols are supported?', a: 'TCP, UDP, HTTP, HTTPS, gRPC, WebSocket, Kafka, NATS, RabbitMQ, FIX, MQTT, and custom protocols.' }, { q: 'How do connection templates work?', a: 'Save a connection configuration as a template. When creating new connections, select the template and fill in source/destination only.' }],
  },
  '/alerts': {
    title: 'Alert Dashboard', overview: 'Monitor active alerts, configure alert rules, and manage notification channels. Alerts are triggered when metrics cross defined thresholds.',
    whenToUse: 'Use to investigate active alerts, acknowledge and resolve incidents, configure new alert rules, or set up notification channels.',
    bestPractices: ['Set alert rules with appropriate thresholds to avoid alert fatigue', 'Configure multiple notification channels for critical alerts', 'Review alert history weekly to tune rules'],
    relatedDocs: [{ title: 'Alert Engine Spec', path: '22_SprintPlanning/Sprint_25/' }, { title: 'API Catalog', path: '07_APIs/APICatalog.md' }],
    faqs: [{ q: 'What notification channels are supported?', a: 'Email (SMTP), Slack, Microsoft Teams, WhatsApp, Telegram, SMS, Webhook, and PagerDuty.' }, { q: 'How do I acknowledge an alert?', a: 'Click the alert row and select Acknowledge. This stops notifications and starts the resolution timer.' }],
  },
}

export function HelpSidebar({ onClose }: { onClose: () => void }) {
  const { pathname } = useLocation()
  const help = pageHelp[pathname] || pageHelp['/']

  return (
    <motion.div initial={{ x: 300, opacity: 0 }} animate={{ x: 0, opacity: 1 }} exit={{ x: 300, opacity: 0 }} transition={{ type: 'spring', damping: 25 }} className="fixed right-0 top-0 bottom-0 w-96 bg-gray-900 border-l border-gray-800 z-40 overflow-y-auto shadow-2xl">
      <div className="sticky top-0 bg-gray-900 border-b border-gray-800 p-4 flex items-center justify-between">
        <h2 className="text-white font-semibold text-sm flex items-center gap-2"><HelpCircle size={16} className="text-blue-400" />Context Help</h2>
        <button onClick={onClose} className="p-1.5 rounded-lg hover:bg-gray-800 text-gray-400"><X size={16} /></button>
      </div>
      <div className="p-4 space-y-5">
        <section>
          <h3 className="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">Overview</h3>
          <p className="text-gray-300 text-sm leading-relaxed">{help.overview}</p>
        </section>
        <section>
          <h3 className="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">When to Use</h3>
          <p className="text-gray-300 text-sm">{help.whenToUse}</p>
        </section>
        <section>
          <h3 className="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">Best Practices</h3>
          <ul className="space-y-1.5">
            {help.bestPractices.map((bp, i) => <li key={i} className="text-gray-300 text-sm flex items-start gap-2"><span className="text-blue-400 mt-0.5">•</span>{bp}</li>)}
          </ul>
        </section>
        <section>
          <h3 className="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">FAQs</h3>
          <div className="space-y-3">
            {help.faqs.map((faq, i) => <div key={i} className="bg-gray-800/50 rounded-lg p-3"><div className="text-white text-sm font-medium">{faq.q}</div><div className="text-gray-400 text-xs mt-1">{faq.a}</div></div>)}
          </div>
        </section>
        <section>
          <h3 className="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">Related Documentation</h3>
          {help.relatedDocs.map((doc, i) => <a key={i} href="#" className="flex items-center gap-2 text-blue-400 text-sm hover:underline py-1"><FileText size={12} />{doc.title}</a>)}
        </section>
        <button onClick={() => window.open('/kb', '_blank')} className="w-full py-2 bg-gray-800 hover:bg-gray-700 text-gray-300 rounded-lg text-sm flex items-center justify-center gap-2 transition-all">
          <BookOpen size={14} />Open Full Knowledge Base <ExternalLink size={12} />
        </button>
      </div>
    </motion.div>
  )
}
