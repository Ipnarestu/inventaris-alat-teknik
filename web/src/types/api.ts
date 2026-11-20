export interface SqlitePragmaStatus {
  journal_mode: string
  foreign_keys: number
  busy_timeout: number
  synchronous: number
}

export interface HealthResponse {
  status: 'ok' | 'degraded' | 'error'
  service: string
  environment: string
  timestamp: string
  database: 'connected' | 'disconnected'
  sqlite?: SqlitePragmaStatus
}

export interface ListMeta {
  total: number
  page: number
  per_page: number
  total_pages: number
  module_state: string
  database_ok: boolean
}

export interface ApiItemResponse<T> {
  status: string
  message: string
  data: T
}

export interface PaginatedResponse<T> {
  status: string
  message: string
  meta: ListMeta
  data: T[]
}

export interface Category {
  id: number
  name: string
  description: string
  product_count: number
  created_at: string
  updated_at: string
}

export interface CategoryPayload {
  name: string
  description: string
}

export interface Brand {
  id: number
  name: string
  description: string
  product_count: number
  created_at: string
  updated_at: string
}

export interface BrandPayload {
  name: string
  description: string
}

export interface Product {
  id: number
  sku: string
  name: string
  category_id: number | null
  category_name: string
  brand_id: number | null
  brand_name: string
  size: string
  material: string
  technical_specs: string
  unit: string
  current_stock: number
  minimum_stock: number
  selling_price: number
  is_serialized: boolean
  description: string
  is_active: boolean
  is_low_stock: boolean
  created_at: string
  updated_at: string
}

export interface ProductPayload {
  sku: string
  name: string
  category_id: number | null
  brand_id: number | null
  size: string
  material: string
  technical_specs: string
  unit: string
  minimum_stock: number
  selling_price: number
  is_serialized: boolean
  description: string
  is_active?: boolean
}

export interface ProductFilterParams {
  search?: string
  category_id?: number | null
  brand_id?: number | null
  status?: 'all' | 'active' | 'inactive'
  low_stock?: boolean
  sort_by?: 'sku' | 'name' | 'current_stock' | 'selling_price' | 'updated_at'
  sort_dir?: 'asc' | 'desc'
  page?: number
  per_page?: number
}

export type ProductListResponse = PaginatedResponse<Product>

export interface Customer {
  id: number
  code: string
  name: string
  company_name: string
  address: string
  city: string
  phone: string
  email: string
  tax_number: string
  notes: string
  transaction_count: number
  created_at: string
  updated_at: string
}

export interface CustomerPayload {
  code: string
  name: string
  company_name: string
  address: string
  city: string
  phone: string
  email: string
  tax_number: string
  notes: string
}

export interface Supplier {
  id: number
  code: string
  name: string
  company_name: string
  address: string
  city: string
  phone: string
  email: string
  notes: string
  transaction_count: number
  created_at: string
  updated_at: string
}

export interface SupplierPayload {
  code: string
  name: string
  company_name: string
  address: string
  city: string
  phone: string
  email: string
  notes: string
}

export interface MasterFilterParams {
  search?: string
  page?: number
  per_page?: number
}

export interface EquipmentDomainSpec {
  id: string
  code: string
  title: string
  subtitle: string
  keyParameters: string[]
  exampleItems: string
}
