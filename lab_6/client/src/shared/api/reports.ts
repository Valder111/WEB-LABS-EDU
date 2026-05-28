import { cachedListFetch } from './cache/fetch'
import { cacheKeys } from './cache/keys'
import { publishCacheStatus } from './cache/status'
import { ApiError, apiFetch } from './http'

export type EquipmentStatusRow = {
  status: string
  count: number
}

export type ReportEquipmentStatusData = {
  report_type?: string
  data?: EquipmentStatusRow[]
}

export type LaborantLoadRow = Record<string, unknown>

export const reportsApi = {
  async equipmentStatus() {
    const r = await cachedListFetch<ReportEquipmentStatusData>(
      cacheKeys.reportEquipmentStatus(),
      '/api/reports/equipment-status',
    )
    publishCacheStatus({
      resource: 'report:equipment-status',
      clientSource: r.source,
      serverCache: r.serverCache ?? r.meta?.cache,
      at: Date.now(),
    })
    return r.data
  },
  laborantLoad() {
    return apiFetch<{ report_type?: string; data?: LaborantLoadRow[] }>('/api/reports/laborant-load')
  },
}

/** Скачать PDF-отчёт (сессия в cookie). */
export async function downloadReportPdf(apiPath: string, filename: string): Promise<void> {
  const res = await fetch(apiPath, { credentials: 'include' })
  if (!res.ok) {
    let msg = `HTTP ${res.status}`
    try {
      const j = (await res.json()) as { error?: { message?: string } }
      if (j?.error?.message) msg = j.error.message
    } catch {
      /* не JSON */
    }
    throw new ApiError(msg, { status: res.status })
  }
  const blob = await res.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}
