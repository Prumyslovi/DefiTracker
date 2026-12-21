export type ClientLogEntry = {
  timestamp: string
  level: 'error' | 'warning'
  category: string
  message: string
  details?: Record<string, unknown>
}

const MAX_ENTRIES = 200
const entries: ClientLogEntry[] = []

export function writeClientLog(entry: Omit<ClientLogEntry, 'timestamp'>) {
  const complete: ClientLogEntry = { ...entry, timestamp: new Date().toISOString() }
  entries.push(complete)
  if (entries.length > MAX_ENTRIES) entries.shift()

  if (complete.level === 'error') {
    console.error('[DefiTracker]', complete.message, complete.details ?? {})
  } else {
    console.warn('[DefiTracker]', complete.message, complete.details ?? {})
  }
}

export function getRecentClientLogs(): ClientLogEntry[] {
  return entries.map((entry) => ({ ...entry, details: entry.details ? { ...entry.details } : undefined }))
}

export function downloadClientLogs() {
  const blob = new Blob([JSON.stringify(getRecentClientLogs(), null, 2)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = `defitracker-frontend-logs-${new Date().toISOString().replace(/[:.]/g, '-')}.json`
  anchor.click()
  URL.revokeObjectURL(url)
}

declare global {
  interface Window {
    downloadDefiTrackerLogs: typeof downloadClientLogs
    getDefiTrackerLogs: typeof getRecentClientLogs
  }
}

if (typeof window !== 'undefined') {
  window.downloadDefiTrackerLogs = downloadClientLogs
  window.getDefiTrackerLogs = getRecentClientLogs
}
