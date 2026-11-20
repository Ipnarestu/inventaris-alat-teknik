import { useQuery } from '@tanstack/react-query'
import { systemService } from '../services/system-service'

export const SYSTEM_QUERY_KEYS = {
  health: ['system', 'health'] as const,
  productsPlaceholder: ['products', 'placeholder'] as const,
}

export function useSystemHealth() {
  return useQuery({
    queryKey: SYSTEM_QUERY_KEYS.health,
    queryFn: systemService.getHealth,
    refetchInterval: 30_000,
  })
}

export function useProductsPlaceholder() {
  return useQuery({
    queryKey: SYSTEM_QUERY_KEYS.productsPlaceholder,
    queryFn: systemService.getProductsPlaceholder,
  })
}
