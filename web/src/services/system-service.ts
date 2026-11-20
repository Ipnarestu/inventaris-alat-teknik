import { apiClient } from '../lib/api-client'
import type { HealthResponse, ProductListResponse } from '../types/api'

export const systemService = {
  getHealth: () => apiClient.get<HealthResponse>('/health'),
  getProductsPlaceholder: () => apiClient.get<ProductListResponse>('/products'),
}
