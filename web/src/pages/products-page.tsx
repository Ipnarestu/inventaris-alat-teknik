import { flexRender } from '@tanstack/react-table'
import {
  getCoreRowModel,
  legacyCreateColumnHelper,
  type LegacyColumnDef,
  useLegacyTable,
} from '@tanstack/react-table/legacy'
import {
  AlertTriangle,
  ArrowDown,
  ArrowUp,
  ArrowUpDown,
  Barcode,
  Boxes,
  ChevronLeft,
  ChevronRight,
  Eye,
  Pencil,
  Plus,
  Power,
  RotateCcw,
  Search,
  Trash2,
} from 'lucide-react'
import { type FormEvent, useEffect, useMemo, useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useSearchParams } from 'react-router-dom'
import { masterService } from '../services/master-service'
import { apiClient } from '../lib/api-client'
import { confirmAction, promptStockQuantity, showError, showSuccess } from '../lib/alerts'
import { Badge } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '../components/ui/card'
import {
  Modal,
} from '../components/ui/modal'
import {
  MASTER_KEYS,
  useBrands,
  useCategories,
  useCreateProduct,
  useCreateCategory,
  useCreateBrand,
  useDeleteProduct,
  useProducts,
  useUpdateProduct,
  useUpdateProductStatus,
} from '../hooks/use-master'
import {
  formatQuantity,
  formatRupiah,
} from '../lib/utils'
import type {
  Product,
  ProductFilterParams,
  ProductPayload,
} from '../types/api'

const COMMON_UNITS = ['unit', 'pcs', 'set', 'meter', 'batang', 'roll', 'box', 'liter', 'kg']

interface ProductFormState {
  sku: string
  name: string
  category_id: string
  brand_id: string
  size: string
  material: string
  technical_specs: string
  unit: string
  selling_price: string
  is_serialized: boolean
  description: string
  is_active: boolean
}

const INITIAL_FORM_STATE: ProductFormState = {
  sku: '',
  name: '',
  category_id: '',
  brand_id: '',
  size: '',
  material: '',
  technical_specs: '',
  unit: 'unit',
  selling_price: '0',
  is_serialized: false,
  description: '',
  is_active: true,
}

const columnHelper = legacyCreateColumnHelper<Product>()

type MasterOption = { id: number; name: string }

function ProductMasterField({
  id, label, itemLabel, value, options, loading, failed, disabled, onChange, onAdd, onRetry,
}: {
  id: string
  label: string
  itemLabel: string
  value: string
  options: MasterOption[]
  loading: boolean
  failed: boolean
  disabled: boolean
  onChange: (value: string) => void
  onAdd: (name: string) => Promise<MasterOption>
  onRetry: () => void
}) {
  const [adding, setAdding] = useState(false)
  const [name, setName] = useState('')
  const [saved, setSaved] = useState<MasterOption | null>(null)
  const [saving, setSaving] = useState(false)
  const visibleOptions = saved && !options.some(option => option.id === saved.id)
    ? [...options, saved]
    : options

  async function add() {
    if (!name.trim() || saving || disabled) return
    setSaving(true)
    try {
      const option = await onAdd(name.trim())
      setSaved(option)
      onChange(String(option.id))
      setName('')
      setAdding(false)
      void showSuccess()
    } catch (err) {
      void showError(err, 'Gagal menyimpan data master.')
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="form-field">
      <label className="form-label" htmlFor={id}>{label}</label>
      <select id={id} className="ui-select" disabled={disabled} value={value} onChange={event => onChange(event.target.value)}>
        <option value="">Tanpa {itemLabel}</option>
        {visibleOptions.map(option => <option key={option.id} value={option.id}>{option.name}</option>)}
        {value && !visibleOptions.some(option => String(option.id) === value) && (
          <option value={value}>{itemLabel} terpilih (#{value})</option>
        )}
      </select>
      {loading && <span className="form-hint">Memuat {itemLabel.toLowerCase()}...</span>}
      {failed && (
        <span className="form-hint text-danger">
          Daftar gagal dimuat. <Button type="button" size="sm" variant="outline" onClick={onRetry}>Coba lagi</Button>
        </span>
      )}
      {!loading && !failed && visibleOptions.length === 0 && (
        <span className="form-hint">Belum ada {itemLabel.toLowerCase()}.</span>
      )}
      {adding ? (
        <>
          <label className="form-label" htmlFor={id + '-new'}>Nama {itemLabel} baru</label>
          <div className="product-master-entry">
            <input id={id + '-new'} className="ui-input" value={name} maxLength={100}
              onChange={event => setName(event.target.value)}
              onKeyDown={event => {
                if (event.key === 'Enter') {
                  event.preventDefault()
                  void add()
                }
              }}
            />
            <Button type="button" size="sm" onClick={() => void add()} disabled={disabled || saving || !name.trim()}>Simpan {itemLabel}</Button>
            <Button type="button" size="sm" variant="outline" onClick={() => setAdding(false)} disabled={saving}>Batal</Button>
          </div>
        </>
      ) : (
        <Button type="button" size="sm" variant="outline" disabled={disabled} onClick={() => setAdding(true)}>Tambah {itemLabel}</Button>
      )}
    </div>
  )
}

function ProductPhoto({ id, revision, name }: { id: number; revision: number; name: string }) {
  const [unavailable, setUnavailable] = useState(false)
  if (unavailable) return null
  return <img className="product-photo-preview" src={apiClient.url('/products/' + id + '/photo?v=' + revision)}
    alt={'Foto ' + name} onError={() => setUnavailable(true)} />
}

function ProductThumbnail({ id, name, revision }: { id: number; name: string; revision: number }) {
  const [unavailable, setUnavailable] = useState(false)
  return <span className="catalog-thumb">
    {unavailable ? <Boxes size={17} aria-label="Tanpa foto" /> :
      <img src={apiClient.url('/products/' + id + '/photo?v=' + revision)} alt={'Foto ' + name}
        loading="lazy" onError={() => setUnavailable(true)} />}
  </span>
}

export function ProductsPage() {
  const queryClient = useQueryClient()
  const [searchInput, setSearchInput] = useState('')
  const [filter, setFilter] = useState<ProductFilterParams>({
    search: '',
    category_id: null,
    brand_id: null,
    status: 'all',
    low_stock: false,
    sort_by: undefined,
    sort_dir: 'asc',
    page: 1,
    per_page: 10,
  })

  const [formModalOpen, setFormModalOpen] = useState(false)
  const [editingProduct, setEditingProduct] = useState<Product | null>(null)
  const [formState, setFormState] = useState<ProductFormState>(INITIAL_FORM_STATE)
  const [formError, setFormError] = useState<string | null>(null)
  const [photo, setPhoto] = useState<File | null>(null)
  const [photoPreview, setPhotoPreview] = useState('')
  const [photoRevision, setPhotoRevision] = useState(0)
  const [savingProduct, setSavingProduct] = useState(false)
  const [photoError, setPhotoError] = useState('')
  useEffect(() => {
    if (!photo) {
      setPhotoPreview('')
      return
    }
    const url = URL.createObjectURL(photo)
    setPhotoPreview(url)
    return () => URL.revokeObjectURL(url)
  }, [photo])

  const [detailProduct, setDetailProduct] = useState<Product | null>(null)
  const [searchParams, setSearchParams] = useSearchParams()
  const linkedId = Number(searchParams.get('produk'))
  const hasLinkedProduct = Number.isSafeInteger(linkedId) && linkedId > 0
  const linkedProduct = useQuery({
    queryKey: MASTER_KEYS.productDetail(linkedId),
    queryFn: () => masterService.getProductById(linkedId),
    enabled: hasLinkedProduct,
    retry: false,
  })

  useEffect(() => {
    if (hasLinkedProduct && linkedProduct.data) {
      setDetailProduct(linkedProduct.data.data)
    }
  }, [hasLinkedProduct, linkedProduct.data])

  function closeProductDetail() {
    setDetailProduct(null)
    if (searchParams.has('produk')) {
      const next = new URLSearchParams(searchParams)
      next.delete('produk')
      setSearchParams(next, { replace: true })
    }
  }


  const { data: productsRes, isLoading, isError, error } = useProducts(filter)
  const categoriesQuery = useCategories()
  const brandsQuery = useBrands()
  const createCategory = useCreateCategory()
  const createBrand = useCreateBrand()

  const createMutation = useCreateProduct()
  const updateMutation = useUpdateProduct()
  const statusMutation = useUpdateProductStatus()
  const deleteMutation = useDeleteProduct()

  const categories = categoriesQuery.data?.data ?? []
  const brands = brandsQuery.data?.data ?? []
  const products = productsRes?.data ?? []
  const meta = productsRes?.meta

  const handleSort = (column: NonNullable<ProductFilterParams['sort_by']>) => {
    setFilter((prev) => {
      if (prev.sort_by === column) {
        return {
          ...prev,
          sort_dir: prev.sort_dir === 'asc' ? 'desc' : 'asc',
          page: 1,
        }
      }
      return {
        ...prev,
        sort_by: column,
        sort_dir: 'asc',
        page: 1,
      }
    })
  }

  const renderSortIcon = (column: NonNullable<ProductFilterParams['sort_by']>) => {
    if (filter.sort_by !== column) {
      return <ArrowUpDown size={13} className="sort-icon-muted" />
    }
    return filter.sort_dir === 'asc' ? (
      <ArrowUp size={13} className="sort-icon-active" />
    ) : (
      <ArrowDown size={13} className="sort-icon-active" />
    )
  }

  const openCreateModal = () => {
    setEditingProduct(null)
    setFormState(INITIAL_FORM_STATE)
    setFormError(null)
    setPhoto(null)
    setPhotoError('')
    setFormModalOpen(true)
  }

  const openEditModal = (product: Product) => {
    setEditingProduct(product)
    setFormState({
      sku: product.sku,
      name: product.name,
      category_id: product.category_id ? String(product.category_id) : '',
      brand_id: product.brand_id ? String(product.brand_id) : '',
      size: product.size,
      material: product.material,
      technical_specs: product.technical_specs,
      unit: product.unit,
      selling_price: String(product.selling_price),
      is_serialized: product.is_serialized,
      description: product.description,
      is_active: product.is_active,
    })
    setFormError(null)
    setPhoto(null)
    setPhotoError('')
    setFormModalOpen(true)
  }

  function addStock(product: Product) {
    const requestId = Array.from(crypto.getRandomValues(new Uint8Array(16)),
      value => value.toString(16).padStart(2, '0')).join('')
    return promptStockQuantity(product.unit, formatQuantity(product.current_stock), product.is_serialized, async (quantity, serials) => {
      const { data } = await masterService.addProductStock(product.id, quantity, requestId, serials)
      const applyStock = (current: Product | null) =>
        current?.id === product.id
          ? {
              ...current,
              current_stock: data.stock_after,
              is_low_stock: current.minimum_stock > 0 && data.stock_after < current.minimum_stock,
            }
          : current

      setEditingProduct(applyStock)
      setDetailProduct(applyStock)
      void queryClient.invalidateQueries({ queryKey: ['products'] })
      void queryClient.invalidateQueries({ queryKey: ['business-dashboard', 'inventory'] })
      void queryClient.invalidateQueries({ queryKey: ['business-dashboard', 'stock'] })
    })
  }

  const handleFormSubmit = async (e: FormEvent) => {
    e.preventDefault()
    if (savingProduct || photoError || createCategory.isPending || createBrand.isPending) return
    setFormError(null)

    const sku = formState.sku.trim().toUpperCase()
    const name = formState.name.trim()
    const unit = formState.unit.trim()

    if (!sku) {
      setFormError('SKU produk wajib diisi.')
      return
    }
    if (!name) {
      setFormError('Nama produk wajib diisi.')
      return
    }
    if (!unit) {
      setFormError('Satuan ukur produk wajib diisi.')
      return
    }

    const sellingPrice = Number(formState.selling_price.trim())
    if (!Number.isInteger(sellingPrice) || sellingPrice < 0) {
      setFormError('Harga jual harus berupa bilangan bulat Rupiah (>= 0).')
      return
    }

    const payload: ProductPayload = {
      sku,
      name,
      category_id: formState.category_id ? Number(formState.category_id) : null,
      brand_id: formState.brand_id ? Number(formState.brand_id) : null,
      size: formState.size.trim(),
      material: formState.material.trim(),
      technical_specs: formState.technical_specs.trim(),
      unit,
      minimum_stock: editingProduct?.minimum_stock ?? 0,
      selling_price: sellingPrice,
      is_serialized: formState.is_serialized,
      description: formState.description.trim(),
      is_active: formState.is_active,
    }

    setSavingProduct(true)
    try {
      const res = editingProduct
        ? await updateMutation.mutateAsync({ id: editingProduct.id, payload })
        : await createMutation.mutateAsync(payload)
      if (detailProduct?.id === res.data.id) setDetailProduct(res.data)
      if (photo) {
        try {
          await apiClient.putFile('/products/' + res.data.id + '/photo', photo)
          setPhotoRevision(revision => revision + 1)
        } catch (err) {
          setEditingProduct(res.data)
          const message = err instanceof Error ? err.message : 'Gagal mengunggah foto.'
          void showError(new Error('Data produk sudah tersimpan. Foto gagal disimpan. ' + message), message)
          return
        }
      }

      setPhoto(null)
      setFormModalOpen(false)
      void showSuccess()
    } catch (err) {
      void showError(err, 'Gagal menyimpan produk.')
    } finally {
      setSavingProduct(false)
    }
  }

  const handleToggleStatus = (statusTarget: Product) => confirmAction({
    title: statusTarget.is_active ? 'Nonaktifkan Produk' : 'Aktifkan Kembali Produk',
    text: statusTarget.is_active
      ? `Apakah Anda yakin ingin menonaktifkan produk "${statusTarget.name}" (${statusTarget.sku})? Produk nonaktif tetap tersimpan di histori namun ditandai tidak aktif.`
      : `Apakah Anda yakin ingin mengaktifkan kembali produk "${statusTarget.name}" (${statusTarget.sku})?`,
    confirmButtonText: statusTarget.is_active ? 'Ya, Nonaktifkan' : 'Ya, Aktifkan',
    danger: statusTarget.is_active,
    failureMessage: 'Gagal mengubah status produk.',
    run: async () => {
      const nextStatus = !statusTarget.is_active
      const res = await statusMutation.mutateAsync({
        id: statusTarget.id,
        isActive: nextStatus,
      })
      setDetailProduct(current => current?.id === statusTarget.id ? res.data : current)
    },
  })

  const handleDelete = (deleteTarget: Product) => confirmAction({
    title: 'Hapus Produk dari Katalog',
    text: `Apakah Anda yakin ingin menghapus produk "${deleteTarget.name}" (${deleteTarget.sku})? Produk yang sudah memiliki riwayat transaksi atau nomor seri akan ditolak secara otomatis oleh sistem.`,
    confirmButtonText: 'Hapus Permanen',
    failureMessage: 'Gagal menghapus produk.',
    run: async () => {
      await deleteMutation.mutateAsync(deleteTarget.id)
      setDetailProduct(current => current?.id === deleteTarget.id ? null : current)
    },
  })

  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const columns = useMemo<Array<LegacyColumnDef<Product, any>>>(
    () => [
      columnHelper.display({
        id: 'photo',
        header: 'Foto',
        cell: (info) => <ProductThumbnail id={info.row.original.id} name={info.row.original.name} revision={photoRevision} />,
      }),
      columnHelper.accessor('sku', {
        header: () => (
          <button
            type="button"
            className="table-sort-btn"
            onClick={() => handleSort('sku')}
          >
            <span>SKU</span>
            {renderSortIcon('sku')}
          </button>
        ),
        cell: (info) => (
          <div className="sku-cell">
            <code className="sku-code" title={info.getValue()}>{info.getValue()}</code>
            {info.row.original.is_serialized && (
              <span className="serial-tag" title="Produk berserial number unik">
                <Barcode size={12} /> SN
              </span>
            )}
          </div>
        ),
      }),
      columnHelper.accessor('name', {
        header: () => (
          <button
            type="button"
            className="table-sort-btn"
            onClick={() => handleSort('name')}
          >
            <span>Nama Produk</span>
            {renderSortIcon('name')}
          </button>
        ),
        cell: (info) => (
          <div className="product-name-cell">
            <span className="product-name-primary" title={info.getValue()}>{info.getValue()}</span>
          </div>
        ),
      }),
      columnHelper.accessor('category_name', {
        header: 'Kategori',
        cell: (info) => info.getValue() || <span className="text-muted">-</span>,
      }),
      columnHelper.accessor('brand_name', {
        header: 'Brand',
        cell: (info) => info.getValue() || <span className="text-muted">-</span>,
      }),
      columnHelper.accessor('size', {
        header: 'Ukuran',
        cell: (info) => info.getValue() || <span className="text-muted">-</span>,
      }),
      columnHelper.accessor('current_stock', {
        header: () => (
          <button
            type="button"
            className="table-sort-btn"
            onClick={() => handleSort('current_stock')}
          >
            <span>Stok</span>
            {renderSortIcon('current_stock')}
          </button>
        ),
        cell: (info) => {
          const row = info.row.original
          return (
            <div className="stock-cell">
              <span
                className={
                  row.is_low_stock ? 'stock-value stock-value-low' : 'stock-value'
                }
              >
                {formatQuantity(info.getValue())}
              </span>
              {row.is_low_stock && (
                <Badge variant="warning" className="low-stock-badge">
                  <AlertTriangle size={11} /> Rendah
                </Badge>
              )}
            </div>
          )
        },
      }),
      columnHelper.accessor('unit', {
        header: 'Satuan',
        cell: (info) => <span className="unit-pill">{info.getValue()}</span>,
      }),
      columnHelper.accessor('selling_price', {
        header: () => (
          <button
            type="button"
            className="table-sort-btn"
            onClick={() => handleSort('selling_price')}
          >
            <span>Harga Jual</span>
            {renderSortIcon('selling_price')}
          </button>
        ),
        cell: (info) => (
          <span className="price-text">{formatRupiah(info.getValue())}</span>
        ),
      }),
      columnHelper.accessor('is_active', {
        header: 'Status',
        cell: (info) =>
          info.getValue() ? (
            <Badge variant="success">Aktif</Badge>
          ) : (
            <Badge variant="neutral">Nonaktif</Badge>
          ),
      }),
      columnHelper.display({
        id: 'actions',
        header: 'Aksi',
        cell: (info) => {
          const product = info.row.original
          return (
            <div className="table-actions">
              <Button
                variant="ghost"
                size="sm"
                title="Lihat Detail Produk"
                onClick={() => setDetailProduct(product)}
              >
                <Eye size={15} />
              </Button>
              <Button
                variant="ghost"
                size="sm"
                title="Edit Produk"
                onClick={() => openEditModal(product)}
              >
                <Pencil size={15} />
              </Button>
              <Button
                variant="ghost"
                size="sm"
                title={product.is_active ? 'Nonaktifkan Produk' : 'Aktifkan Produk'}
                onClick={() => void handleToggleStatus(product)}
              >
                <Power
                  size={15}
                  className={product.is_active ? 'text-warning' : 'text-success'}
                />
              </Button>
              <Button
                variant="ghost"
                size="sm"
                title="Hapus Produk (bila belum pernah bertransaksi)"
                onClick={() => void handleDelete(product)}
              >
                <Trash2 size={15} className="text-danger" />
              </Button>
            </div>
          )
        },
      }),
    ],
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [filter.sort_by, filter.sort_dir, photoRevision],
  )

  const table = useLegacyTable({
    data: products,
    columns,
    getCoreRowModel: getCoreRowModel(),
  })

  const handleSearchSubmit = (e: FormEvent) => {
    e.preventDefault()
    setFilter((prev) => ({
      ...prev,
      search: searchInput.trim(),
      page: 1,
    }))
  }

  const handleResetFilters = () => {
    setSearchInput('')
    setFilter({
      search: '',
      category_id: null,
      brand_id: null,
      status: 'all',
      low_stock: false,
      sort_by: undefined,
      sort_dir: 'asc',
      page: 1,
      per_page: 10,
    })
  }

  return (
    <div className="page-stack">
      {hasLinkedProduct && linkedProduct.isPending && <p role="status">Memuat detail produk...</p>}
      {hasLinkedProduct && linkedProduct.isError && (
        <p className="text-danger" role="alert">
          {linkedProduct.error.message} <Button size="sm" variant="outline" onClick={closeProductDetail}>Tutup</Button>
        </p>
      )}

      <div className="page-header-row">
        <div>
          <h2 className="section-title">Katalog Produk</h2>
        </div>
        <div className="page-header-actions">
          <Button variant="primary" size="md" onClick={openCreateModal}>
            <Plus size={16} />
            <span>Tambah Produk Baru</span>
          </Button>
        </div>
      </div>


      {/* Filter & Search Bar */}
      <Card>
        <CardContent className="filter-bar-content">
          <form onSubmit={handleSearchSubmit} className="filter-search-form">
            <div className="search-input-wrapper">
              <Search size={16} className="search-input-icon" />
              <input
                type="text"
                className="ui-input search-input-with-icon"
                placeholder="Cari SKU atau nama produk"
                aria-label="Cari produk"
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
              />
            </div>
            <Button type="submit" variant="secondary" size="md">
              Cari
            </Button>
          </form>

          <div className="filter-controls-row">
            <div className="filter-group">
              <select
                aria-label="Filter Kategori"
                className="ui-select"
                value={filter.category_id ?? ''}
                onChange={(e) =>
                  setFilter((prev) => ({
                    ...prev,
                    category_id: e.target.value ? Number(e.target.value) : null,
                    page: 1,
                  }))
                }
              >
                <option value="">Semua Kategori</option>
                {categories.map((cat) => (
                  <option key={cat.id} value={cat.id}>
                    {cat.name}
                  </option>
                ))}
              </select>

              <select
                aria-label="Filter Brand"
                className="ui-select"
                value={filter.brand_id ?? ''}
                onChange={(e) =>
                  setFilter((prev) => ({
                    ...prev,
                    brand_id: e.target.value ? Number(e.target.value) : null,
                    page: 1,
                  }))
                }
              >
                <option value="">Semua Brand / Merek</option>
                {brands.map((b) => (
                  <option key={b.id} value={b.id}>
                    {b.name}
                  </option>
                ))}
              </select>

              <select
                aria-label="Filter Status"
                className="ui-select"
                value={filter.status ?? 'all'}
                onChange={(e) =>
                  setFilter((prev) => ({
                    ...prev,
                    status: e.target.value as ProductFilterParams['status'],
                    page: 1,
                  }))
                }
              >
                <option value="all">Semua Status</option>
                <option value="active">Status: Aktif</option>
                <option value="inactive">Status: Nonaktif</option>
              </select>

              <label className="checkbox-filter-label">
                <input
                  type="checkbox"
                  checked={Boolean(filter.low_stock)}
                  onChange={(e) =>
                    setFilter((prev) => ({
                      ...prev,
                      low_stock: e.target.checked,
                      page: 1,
                    }))
                  }
                />
                <span>Hanya Stok Rendah</span>
              </label>
            </div>

            <Button
              variant="ghost"
              size="sm"
              onClick={handleResetFilters}
              title="Reset seluruh filter pencarian"
            >
              <RotateCcw size={14} />
              <span>Reset Filter</span>
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* Tabel Katalog Produk */}
      <Card>
        <CardHeader>
          <div className="card-header-split">
            <div>
              <CardTitle>Daftar Produk</CardTitle>
              <CardDescription>{meta?.total ?? 0} produk</CardDescription>
            </div>
          </div>
        </CardHeader>
        <CardContent className="table-card-content">
          {isLoading ? (
            <div className="empty-state-box">Memuat data katalog produk...</div>
          ) : isError ? (
            <div className="empty-state-box text-danger">
              Gagal memuat katalog produk:{' '}
              {error instanceof Error ? error.message : 'Kesalahan jaringan'}
            </div>
          ) : products.length === 0 ? (
            <div className="empty-state-box">
              <Boxes size={32} className="text-muted" />
              <div className="empty-state-title">Belum Ada Produk Ditemukan</div>
              <p className="empty-state-desc">
                Silakan tambahkan produk baru atau ubah kriteria pencarian dan filter
                di atas.
              </p>
              <Button variant="primary" size="sm" onClick={openCreateModal}>
                <Plus size={15} />
                <span>Tambah Produk Pertama</span>
              </Button>
            </div>
          ) : (
            <>
              <div className="data-table-wrapper">
                <table className="data-table">
                  <thead>
                    {table.getHeaderGroups().map((headerGroup) => (
                      <tr key={headerGroup.id}>
                        {headerGroup.headers.map((header) => (
                          <th key={header.id}>
                            {header.isPlaceholder
                              ? null
                              : flexRender(
                                  header.column.columnDef.header,
                                  header.getContext(),
                                )}
                          </th>
                        ))}
                      </tr>
                    ))}
                  </thead>
                  <tbody>
                    {table.getRowModel().rows.map((row) => (
                      <tr
                        key={row.id}
                        className={!row.original.is_active ? 'row-inactive' : undefined}
                      >
                        {row.getVisibleCells().map((cell) => (
                          <td key={cell.id}>
                            {flexRender(
                              cell.column.columnDef.cell,
                              cell.getContext(),
                            )}
                          </td>
                        ))}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              {/* Pagination Controls */}
              <div className="pagination-bar">
                <div className="pagination-info">
                  Halaman <strong>{meta?.page ?? 1}</strong> dari{' '}
                  <strong>{meta?.total_pages ?? 1}</strong> ({meta?.total ?? 0}{' '}
                  produk)
                </div>
                <div className="pagination-controls">
                  <select
                    aria-label="Jumlah baris per halaman"
                    className="ui-select pagination-select"
                    value={filter.per_page ?? 10}
                    onChange={(e) =>
                      setFilter((prev) => ({
                        ...prev,
                        per_page: Number(e.target.value),
                        page: 1,
                      }))
                    }
                  >
                    <option value={10}>10 / halaman</option>
                    <option value={25}>25 / halaman</option>
                    <option value={50}>50 / halaman</option>
                  </select>
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={(meta?.page ?? 1) <= 1}
                    onClick={() =>
                      setFilter((prev) => ({
                        ...prev,
                        page: Math.max(1, (prev.page ?? 1) - 1),
                      }))
                    }
                  >
                    <ChevronLeft size={15} />
                    <span>Sebelumnya</span>
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={(meta?.page ?? 1) >= (meta?.total_pages ?? 1)}
                    onClick={() =>
                      setFilter((prev) => ({
                        ...prev,
                        page: (prev.page ?? 1) + 1,
                      }))
                    }
                  >
                    <span>Berikutnya</span>
                    <ChevronRight size={15} />
                  </Button>
                </div>
              </div>
            </>
          )}
        </CardContent>
      </Card>

      {/* Modal Tambah / Edit Produk */}
      <Modal
        isOpen={formModalOpen}
        onClose={() => { if (!savingProduct && !createCategory.isPending && !createBrand.isPending) setFormModalOpen(false) }}
        title={editingProduct ? `Edit Produk — ${editingProduct.sku}` : 'Tambah Produk Baru'}
        size="lg"
      >
        <form onSubmit={handleFormSubmit} className="modal-form">
          {formError && (
            <div className="feedback-banner feedback-banner-error">
              <div className="feedback-banner-content">
                <AlertTriangle size={16} />
                <span>{formError}</span>
              </div>
            </div>
          )}

          {editingProduct && <div className="product-stock-action">
            <span>Stok saat ini: <strong>{formatQuantity(editingProduct.current_stock)} {editingProduct.unit}</strong></span>
            <Button type="button" variant="outline" size="sm" disabled={savingProduct}
              onClick={() => void addStock(editingProduct)}><Plus size={14} /> Tambah Stok</Button>
          </div>}

          <section className="product-form-section" aria-labelledby="product-info-title">
            <h4 id="product-info-title">Informasi Produk</h4>
            <div className="form-grid-2">
              <div className="form-field">
                <label className="form-label" htmlFor="prod-sku">SKU / Kode Produk <span className="required-mark">*</span></label>
                <input id="prod-sku" className="ui-input font-mono" value={formState.sku} onChange={e => setFormState(state => ({ ...state, sku: e.target.value.toUpperCase() }))} required />
              </div>
              <div className="form-field">
                <label className="form-label" htmlFor="prod-name">Nama Produk <span className="required-mark">*</span></label>
                <input id="prod-name" className="ui-input" value={formState.name} onChange={e => setFormState(state => ({ ...state, name: e.target.value }))} required />
              </div>
              <ProductMasterField disabled={savingProduct} id="prod-category" label="Kategori" itemLabel="Kategori"
                value={formState.category_id} options={categories} loading={categoriesQuery.isLoading} failed={categoriesQuery.isError}
                onChange={value => setFormState(state => ({ ...state, category_id: value }))}
                onRetry={() => void categoriesQuery.refetch()}
                onAdd={async name => (await createCategory.mutateAsync({ name, description: '' })).data} />
              <ProductMasterField disabled={savingProduct} id="prod-brand" label="Brand" itemLabel="Brand"
                value={formState.brand_id} options={brands} loading={brandsQuery.isLoading} failed={brandsQuery.isError}
                onChange={value => setFormState(state => ({ ...state, brand_id: value }))}
                onRetry={() => void brandsQuery.refetch()}
                onAdd={async name => (await createBrand.mutateAsync({ name, description: '' })).data} />
            </div>
          </section>

          <section className="product-form-section" aria-labelledby="product-spec-title">
            <h4 id="product-spec-title">Spesifikasi Produk</h4>
            <div className="form-grid-2">
              <div className="form-field">
                <label className="form-label" htmlFor="prod-size">Ukuran</label>
                <input id="prod-size" className="ui-input" value={formState.size} onChange={e => setFormState(state => ({ ...state, size: e.target.value }))} />
              </div>
              <div className="form-field">
                <label className="form-label" htmlFor="prod-material">Material</label>
                <input id="prod-material" className="ui-input" value={formState.material} onChange={e => setFormState(state => ({ ...state, material: e.target.value }))} />
              </div>
              <div className="form-field">
                <label className="form-label" htmlFor="prod-unit">Satuan <span className="required-mark">*</span></label>
                <input id="prod-unit" list="unit-options" className="ui-input" value={formState.unit} onChange={e => setFormState(state => ({ ...state, unit: e.target.value }))} required />
                <datalist id="unit-options">{COMMON_UNITS.map(unit => <option key={unit} value={unit} />)}</datalist>
              </div>
              <div className="form-field form-field-full">
                <label className="form-label" htmlFor="prod-specs">Spesifikasi Teknis</label>
                <textarea id="prod-specs" rows={2} className="ui-textarea" value={formState.technical_specs} onChange={e => setFormState(state => ({ ...state, technical_specs: e.target.value }))} />
              </div>
              <div className="form-field form-field-full">
                <label className="form-label" htmlFor="prod-desc">Deskripsi Produk</label>
                <textarea id="prod-desc" rows={3} className="ui-textarea" value={formState.description} onChange={e => setFormState(state => ({ ...state, description: e.target.value }))} />
              </div>
            </div>
          </section>

          <section className="product-form-section" aria-labelledby="product-sales-title">
            <h4 id="product-sales-title">Informasi Penjualan</h4>
            <div className="form-grid-2">
              <div className="form-field">
                <label className="form-label" htmlFor="prod-price">Harga Jual (Rp) <span className="required-mark">*</span></label>
                <input id="prod-price" type="number" min={0} step={1} className="ui-input" value={formState.selling_price} onChange={e => setFormState(state => ({ ...state, selling_price: e.target.value }))} required />
              </div>
            </div>
          </section>

          <section className="product-form-section" aria-labelledby="product-settings-title">
            <h4 id="product-settings-title">Pengaturan Produk</h4>
            <div className="checkbox-stack">
              <label className="checkbox-inline-label">
                <input type="checkbox" checked={formState.is_serialized} onChange={e => setFormState(state => ({ ...state, is_serialized: e.target.checked }))} />
                <span>Produk menggunakan Serial Number</span>
              </label>
              <label className="checkbox-inline-label">
                <input type="checkbox" checked={formState.is_active} onChange={e => setFormState(state => ({ ...state, is_active: e.target.checked }))} />
                <span>Produk aktif</span>
              </label>
            </div>
          </section>

          <section className="product-form-section" aria-labelledby="product-photo-title">
            <h4 id="product-photo-title">Foto Produk</h4>
            <div className="product-photo-field">
              <input id="prod-photo" type="file" accept="image/jpeg,image/png" aria-label="Pilih foto produk" disabled={savingProduct}
                onChange={event => {
                  const file = event.target.files?.[0] ?? null
                  const invalid = file && (file.size > 1024 * 1024 || !['image/jpeg', 'image/png'].includes(file.type))
                  setPhoto(invalid ? null : file)
                  setPhotoError(invalid ? 'Pilih foto JPG atau PNG maksimal 1 MB.' : '')
                }} />
              <span className="form-hint">JPG atau PNG, maks. 1 MB.</span>
              {photoError && <span role="alert" className="form-hint text-danger">{photoError}</span>}
              {photoPreview ? (
                <div className="product-photo-selection">
                  <img className="product-photo-preview" src={photoPreview} alt="Pratinjau foto produk" />
                  <Button type="button" size="sm" variant="outline" onClick={() => { setPhoto(null); setPhotoError(''); const input = document.getElementById('prod-photo') as HTMLInputElement | null; if (input) input.value = '' }}>Hapus pilihan</Button>
                </div>
              ) : editingProduct ? (
                <ProductPhoto key={editingProduct.id + ':' + photoRevision} id={editingProduct.id} revision={photoRevision} name={editingProduct.name} />
              ) : null}
            </div>
          </section>

          <div className="modal-footer">
            <Button
              variant="outline"
              onClick={() => setFormModalOpen(false)}
              disabled={savingProduct || createCategory.isPending || createBrand.isPending}
            >
              Batal
            </Button>
            <Button
              type="submit"
              variant="primary"
              disabled={savingProduct || createCategory.isPending || createBrand.isPending}
            >
              {savingProduct || createCategory.isPending || createBrand.isPending
                ? 'Menyimpan...'
                : editingProduct
                  ? 'Simpan Perubahan'
                  : 'Simpan Produk Baru'}
            </Button>
          </div>
        </form>
      </Modal>

      {/* Modal Detail Produk */}
      <Modal
        isOpen={Boolean(detailProduct)}
        onClose={closeProductDetail}
        title={detailProduct ? `Detail Produk — ${detailProduct.sku}` : 'Detail Produk'}
        subtitle={detailProduct?.name}
        size="lg"
      >
        {detailProduct && (
          <div className="detail-stack product-detail">
            <div className="product-detail-hero">
              <div className="product-detail-image">
                <ProductPhoto key={detailProduct.id + ':' + photoRevision} id={detailProduct.id}
                  revision={photoRevision} name={detailProduct.name} />
              </div>
              <div className="product-detail-heading">
                <h4>{detailProduct.name}</h4>
                <code>{detailProduct.sku}</code>
                <div className="detail-badges-row">
                  <Badge variant={detailProduct.is_active ? 'success' : 'neutral'}>
                    {detailProduct.is_active ? 'Aktif' : 'Nonaktif'}
                  </Badge>
                  {detailProduct.is_serialized && <Badge variant="primary">Serial Number</Badge>}
                </div>
              </div>
            </div>

            {(detailProduct.category_name || detailProduct.brand_name) && (
              <section className="product-detail-section">
                <h5>Klasifikasi</h5>
                <div className="detail-grid">
                  {detailProduct.category_name && <div className="detail-item"><span className="detail-label">Kategori</span><span className="detail-val">{detailProduct.category_name}</span></div>}
                  {detailProduct.brand_name && <div className="detail-item"><span className="detail-label">Brand</span><span className="detail-val">{detailProduct.brand_name}</span></div>}
                </div>
              </section>
            )}
            <section className="product-detail-section">
              <h5>Spesifikasi</h5>
              <div className="detail-grid">
                {detailProduct.size && <div className="detail-item"><span className="detail-label">Ukuran</span><span className="detail-val">{detailProduct.size}</span></div>}
                {detailProduct.material && <div className="detail-item"><span className="detail-label">Material</span><span className="detail-val">{detailProduct.material}</span></div>}
                <div className="detail-item"><span className="detail-label">Satuan</span><span className="detail-val">{detailProduct.unit}</span></div>
                {detailProduct.technical_specs && <div className="detail-item detail-item-full"><span className="detail-label">Spesifikasi Teknis</span><span className="detail-val">{detailProduct.technical_specs}</span></div>}
                {detailProduct.description && <div className="detail-item detail-item-full"><span className="detail-label">Deskripsi</span><span className="detail-val">{detailProduct.description}</span></div>}
              </div>
            </section>
            <div className="product-detail-summary">
              <section className="product-detail-section">
                <h5>Informasi Stok</h5>
                <strong>{formatQuantity(detailProduct.current_stock)} {detailProduct.unit}</strong>
                {detailProduct.is_low_stock && <span className="product-stock-warning">Stok menipis</span>}
              </section>
              <section className="product-detail-section">
                <h5>Harga Jual</h5>
                <strong>{formatRupiah(detailProduct.selling_price)}</strong>
              </section>
            </div>
            <div className="modal-footer">
              <Button variant="outline" onClick={() => {
                const target = detailProduct
                closeProductDetail()
                openEditModal(target)
              }}><Pencil size={14} /><span>Edit Produk</span></Button>
              <Button variant="primary" onClick={closeProductDetail}>Tutup</Button>
            </div>
          </div>
        )}
      </Modal>

      {/* Dialog Konfirmasi Aktifkan / Nonaktifkan */}

      {/* Dialog Konfirmasi Hapus Produk */}
    </div>
  )
}
