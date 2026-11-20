import { useQuery } from '@tanstack/react-query'
import { apiClient } from '../lib/api-client'
import type { SqlitePragmaStatus } from '../types/api'

interface DiagnosticsResponse {
  status: 'healthy' | 'warning' | 'error'
  timestamp: string
  data: { path: string; sqlite: SqlitePragmaStatus; migration: number; tables: number; indexes: number; triggers: number; integrity: string; foreign_key_violations: number }
}
export function useDatabaseDiagnostics() {
  return useQuery({
    queryKey: ['system', 'diagnostics', 'database'],
    queryFn: () => apiClient.get<DiagnosticsResponse>('/diagnostics/database'),
    staleTime: 30_000,
    retry: false,
  })
}
