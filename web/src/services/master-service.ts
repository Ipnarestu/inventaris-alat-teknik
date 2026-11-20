import { apiClient } from '../lib/api-client'
import type {
  ApiItemResponse,
  Brand,
  BrandPayload,
  Category,
  CategoryPayload,
  Customer,
  CustomerPayload,
  MasterFilterParams,
  PaginatedResponse,
  Product,
  ProductFilterParams,
  ProductListResponse,
  ProductPayload,
  Supplier,
  SupplierPayload,
} from '../types/api'

function buildQueryString(params: Record<string, string | number | boolean | null | undefined>): string {
  const searchParams = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null && value !== '') {
      searchParams.set(key, String(value))
    }
  }
  const qs = searchParams.toString()
  return qs ? `?${qs}` : ''
}

export const masterService = {
  // Categories
  getCategories: (search?: string) =>
    apiClient.get<PaginatedResponse<Category>>(`/categories${buildQueryString({ search })}`),
  getCategoryById: (id: number) =>
    apiClient.get<ApiItemResponse<Category>>(`/categories/${id}`),
  createCategory: (payload: CategoryPayload) =>
    apiClient.post<ApiItemResponse<Category>>('/categories', payload),
  updateCategory: (id: number, payload: CategoryPayload) =>
    apiClient.put<ApiItemResponse<Category>>(`/categories/${id}`, payload),
  deleteCategory: (id: number) =>
    apiClient.delete<{ status: string; message: string }>(`/categories/${id}`),

  // Brands
  getBrands: (search?: string) =>
    apiClient.get<PaginatedResponse<Brand>>(`/brands${buildQueryString({ search })}`),
  getBrandById: (id: number) =>
    apiClient.get<ApiItemResponse<Brand>>(`/brands/${id}`),
  createBrand: (payload: BrandPayload) =>
    apiClient.post<ApiItemResponse<Brand>>('/brands', payload),
  updateBrand: (id: number, payload: BrandPayload) =>
    apiClient.put<ApiItemResponse<Brand>>(`/brands/${id}`, payload),
  deleteBrand: (id: number) =>
    apiClient.delete<{ status: string; message: string }>(`/brands/${id}`),

  // Products
  getProducts: (filter: ProductFilterParams) =>
    apiClient.get<ProductListResponse>(
      `/products${buildQueryString({
        search: filter.search,
        category_id: filter.category_id,
        brand_id: filter.brand_id,
        status: filter.status,
        low_stock: filter.low_stock ? 'true' : undefined,
        sort_by: filter.sort_by,
        sort_dir: filter.sort_dir,
        page: filter.page,
        per_page: filter.per_page,
      })}`,
    ),
  getProductById: (id: number) =>
    apiClient.get<ApiItemResponse<Product>>(`/products/${id}`),
  createProduct: (payload: ProductPayload) =>
    apiClient.post<ApiItemResponse<Product>>('/products', payload),
  updateProduct: (id: number, payload: ProductPayload) =>
    apiClient.put<ApiItemResponse<Product>>(`/products/${id}`, payload),
  addProductStock: (id: number, quantity: string, requestId: string, serials: string[]) =>
    apiClient.post<ApiItemResponse<{ stock_after: number }>>(`/products/${id}/stock-additions`, {
      quantity,
      request_id: requestId,
      serial_numbers: serials,
    }),
  updateProductStatus: (id: number, isActive: boolean) =>
    apiClient.patch<ApiItemResponse<Product>>(`/products/${id}/status`, {
      is_active: isActive,
    }),
  deleteProduct: (id: number) =>
    apiClient.delete<{ status: string; message: string }>(`/products/${id}`),

  // Customers
  getCustomers: (filter: MasterFilterParams) =>
    apiClient.get<PaginatedResponse<Customer>>(
      `/customers${buildQueryString({
        search: filter.search,
        page: filter.page,
        per_page: filter.per_page,
      })}`,
    ),
  getCustomerById: (id: number) =>
    apiClient.get<ApiItemResponse<Customer>>(`/customers/${id}`),
  createCustomer: (payload: CustomerPayload) =>
    apiClient.post<ApiItemResponse<Customer>>('/customers', payload),
  updateCustomer: (id: number, payload: CustomerPayload) =>
    apiClient.put<ApiItemResponse<Customer>>(`/customers/${id}`, payload),
  deleteCustomer: (id: number) =>
    apiClient.delete<{ status: string; message: string }>(`/customers/${id}`),

  // Suppliers
  getSuppliers: (filter: MasterFilterParams) =>
    apiClient.get<PaginatedResponse<Supplier>>(
      `/suppliers${buildQueryString({
        search: filter.search,
        page: filter.page,
        per_page: filter.per_page,
      })}`,
    ),
  getSupplierById: (id: number) =>
    apiClient.get<ApiItemResponse<Supplier>>(`/suppliers/${id}`),
  createSupplier: (payload: SupplierPayload) =>
    apiClient.post<ApiItemResponse<Supplier>>('/suppliers', payload),
  updateSupplier: (id: number, payload: SupplierPayload) =>
    apiClient.put<ApiItemResponse<Supplier>>(`/suppliers/${id}`, payload),
  deleteSupplier: (id: number) =>
    apiClient.delete<{ status: string; message: string }>(`/suppliers/${id}`),
}
