import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { masterService } from '../services/master-service'
import type {
  BrandPayload,
  CategoryPayload,
  CustomerPayload,
  MasterFilterParams,
  ProductFilterParams,
  ProductPayload,
  SupplierPayload,
} from '../types/api'

export const MASTER_KEYS = {
  categories: (search?: string) => ['categories', search ?? ''] as const,
  brands: (search?: string) => ['brands', search ?? ''] as const,
  products: (filter: ProductFilterParams) => ['products', filter] as const,
  productDetail: (id: number) => ['products', 'detail', id] as const,
  customers: (filter: MasterFilterParams) => ['customers', filter] as const,
  suppliers: (filter: MasterFilterParams) => ['suppliers', filter] as const,
}

// Categories Hooks
export function useCategories(search?: string) {
  return useQuery({
    queryKey: MASTER_KEYS.categories(search),
    queryFn: () => masterService.getCategories(search),
  })
}

export function useCreateCategory() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: CategoryPayload) => masterService.createCategory(payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['categories'] })
    },
  })
}

export function useUpdateCategory() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: number; payload: CategoryPayload }) =>
      masterService.updateCategory(id, payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['categories'] })
      void queryClient.invalidateQueries({ queryKey: ['products'] })
    },
  })
}

export function useDeleteCategory() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => masterService.deleteCategory(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['categories'] })
    },
  })
}

// Brands Hooks
export function useBrands(search?: string) {
  return useQuery({
    queryKey: MASTER_KEYS.brands(search),
    queryFn: () => masterService.getBrands(search),
  })
}

export function useCreateBrand() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: BrandPayload) => masterService.createBrand(payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['brands'] })
    },
  })
}

export function useUpdateBrand() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: number; payload: BrandPayload }) =>
      masterService.updateBrand(id, payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['brands'] })
      void queryClient.invalidateQueries({ queryKey: ['products'] })
    },
  })
}

export function useDeleteBrand() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => masterService.deleteBrand(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['brands'] })
    },
  })
}

// Products Hooks
export function useProducts(filter: ProductFilterParams) {
  return useQuery({
    queryKey: MASTER_KEYS.products(filter),
    queryFn: () => masterService.getProducts(filter),
  })
}

export function useCreateProduct() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: ProductPayload) => masterService.createProduct(payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['products'] })
      void queryClient.invalidateQueries({ queryKey: ['categories'] })
      void queryClient.invalidateQueries({ queryKey: ['brands'] })
    },
  })
}

export function useUpdateProduct() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: number; payload: ProductPayload }) =>
      masterService.updateProduct(id, payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['products'] })
      void queryClient.invalidateQueries({ queryKey: ['categories'] })
      void queryClient.invalidateQueries({ queryKey: ['brands'] })
    },
  })
}

export function useUpdateProductStatus() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, isActive }: { id: number; isActive: boolean }) =>
      masterService.updateProductStatus(id, isActive),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['products'] })
    },
  })
}

export function useDeleteProduct() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => masterService.deleteProduct(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['products'] })
      void queryClient.invalidateQueries({ queryKey: ['categories'] })
      void queryClient.invalidateQueries({ queryKey: ['brands'] })
    },
  })
}

// Customers Hooks
export function useCustomers(filter: MasterFilterParams) {
  return useQuery({
    queryKey: MASTER_KEYS.customers(filter),
    queryFn: () => masterService.getCustomers(filter),
  })
}

export function useCreateCustomer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: CustomerPayload) => masterService.createCustomer(payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['customers'] })
    },
  })
}

export function useUpdateCustomer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: number; payload: CustomerPayload }) =>
      masterService.updateCustomer(id, payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['customers'] })
    },
  })
}

export function useDeleteCustomer() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => masterService.deleteCustomer(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['customers'] })
    },
  })
}

// Suppliers Hooks
export function useSuppliers(filter: MasterFilterParams) {
  return useQuery({
    queryKey: MASTER_KEYS.suppliers(filter),
    queryFn: () => masterService.getSuppliers(filter),
  })
}

export function useCreateSupplier() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (payload: SupplierPayload) => masterService.createSupplier(payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['suppliers'] })
    },
  })
}

export function useUpdateSupplier() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, payload }: { id: number; payload: SupplierPayload }) =>
      masterService.updateSupplier(id, payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['suppliers'] })
    },
  })
}

export function useDeleteSupplier() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => masterService.deleteSupplier(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['suppliers'] })
    },
  })
}
