import { useQuery } from '@tanstack/react-query'
import { apiClient } from '../lib/api-client'

export type DateRange = { from: string; to: string }
export type Group = 'day' | 'week' | 'month' | 'year'

type Summary = {
  revenue: number
  incoming: number
  outgoing: number
  completed: number
  draft: number
  cancelled: number
  buying_customers: number
}
type Inventory = {
  active_products: number
  categories: number
  brands: number
  low_stock: number
  out_of_stock: number
  customers: number
  suppliers: number
  distribution: { name: string; count: number }[]
}
type Revenue = { date: string; revenue: number }
type Movement = { date: string; unit: string; incoming: number; outgoing: number }
type Page<T> = { items: T[]; has_next: boolean }
type Stock = { id: number; sku: string; name: string; current: number; minimum: number; unit: string }
type TopProduct = { id: number; sku: string; name: string; category: string; unit: string; quantity: number }
type Transaction = { id: number; number: string; date: string; type: 'IN' | 'OUT'; partner: string; items: number; total: number; status: 'COMPLETED' | 'DRAFT' | 'CANCELLED' }

type Resource = {
  summary: Summary
  inventory: Inventory
  revenue: Revenue[]
  movement: Movement[]
  stock: Page<Stock>
  'top-products': Page<TopProduct> & { unit: string; units: string[] }
  transactions: Page<Transaction>
}

export function useBusinessQuery<K extends keyof Resource>(resource: K, filters: Record<string, string> = {}) {
  return useQuery({
    queryKey: ['business-dashboard', resource, filters],
    queryFn: () => {
      const search = new URLSearchParams(filters).toString()
      const endpoint = '/dashboard/' + resource + (search ? '?' + search : '')
      return apiClient.get<{ status: string; data: Resource[K]; updated_at: string }>(endpoint)
    },
    staleTime: 60_000,
    retry: false,
  })
}
