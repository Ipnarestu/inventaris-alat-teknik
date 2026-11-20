import {
  AlertTriangle,
  Building2,
  ChevronLeft,
  ChevronRight,
  Eye,
  Pencil,
  Plus,
  Search,
  Trash2,
  Truck,
} from 'lucide-react'
import { type FormEvent, useState } from 'react'
import { confirmAction, showError, showSuccess } from '../lib/alerts'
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
  useCreateSupplier,
  useDeleteSupplier,
  useSuppliers,
  useUpdateSupplier,
} from '../hooks/use-master'
import { formatTimestamp } from '../lib/utils'
import type { Supplier, SupplierPayload } from '../types/api'

const INITIAL_SUPPLIER_FORM: SupplierPayload = {
  code: '',
  name: '',
  company_name: '',
  address: '',
  city: '',
  phone: '',
  email: '',
  notes: '',
}

export function SuppliersPage() {
  const [searchInput, setSearchInput] = useState('')
  const [searchQuery, setSearchQuery] = useState('')
  const [page, setPage] = useState(1)
  const [perPage, setPerPage] = useState(10)

  const [modalOpen, setModalOpen] = useState(false)
  const [editingItem, setEditingItem] = useState<Supplier | null>(null)
  const [formState, setFormState] = useState<SupplierPayload>(INITIAL_SUPPLIER_FORM)
  const [formError, setFormError] = useState<string | null>(null)

  const [detailItem, setDetailItem] = useState<Supplier | null>(null)

  const {
    data: suppliersRes,
    isLoading,
    isError,
    error,
  } = useSuppliers({ search: searchQuery, page, per_page: perPage })

  const createMutation = useCreateSupplier()
  const updateMutation = useUpdateSupplier()
  const deleteMutation = useDeleteSupplier()

  const suppliers = suppliersRes?.data ?? []
  const meta = suppliersRes?.meta

  const openAddModal = () => {
    setEditingItem(null)
    setFormState(INITIAL_SUPPLIER_FORM)
    setFormError(null)
    setModalOpen(true)
  }

  const openEditModal = (item: Supplier) => {
    setEditingItem(item)
    setFormState({
      code: item.code,
      name: item.name,
      company_name: item.company_name,
      address: item.address,
      city: item.city,
      phone: item.phone,
      email: item.email,
      notes: item.notes,
    })
    setFormError(null)
    setModalOpen(true)
  }

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setFormError(null)

    const code = formState.code.trim().toUpperCase()
    const name = formState.name.trim()
    if (!code) {
      setFormError('Kode pemasok (supplier) wajib diisi.')
      return
    }
    if (!name) {
      setFormError('Nama pemasok wajib diisi.')
      return
    }

    const payload: SupplierPayload = {
      code,
      name,
      company_name: formState.company_name.trim(),
      address: formState.address.trim(),
      city: formState.city.trim(),
      phone: formState.phone.trim(),
      email: formState.email.trim(),
      notes: formState.notes.trim(),
    }

    try {
      if (editingItem) {
        const res = await updateMutation.mutateAsync({
          id: editingItem.id,
          payload,
        })

        if (detailItem?.id === editingItem.id) {
          setDetailItem(res.data)
        }
      } else {
        await createMutation.mutateAsync(payload)
      }
      setModalOpen(false)
      void showSuccess()
    } catch (err) {
      void showError(err, 'Gagal menyimpan data pemasok.')
    }
  }

  const handleDelete = (deleteTarget: Supplier) => confirmAction({
    title: 'Hapus Data Supplier',
    text: deleteTarget.transaction_count > 0
      ? `Supplier "${deleteTarget.name}" (${deleteTarget.code}) memiliki ${deleteTarget.transaction_count} riwayat transaksi. Sistem tidak mengizinkan penghapusan pemasok yang sudah pernah digunakan.`
      : `Apakah Anda yakin ingin menghapus supplier "${deleteTarget.name}" (${deleteTarget.code})?`,
    confirmButtonText: 'Hapus Supplier',
    failureMessage: 'Gagal menghapus pemasok.',
    run: async () => {
      await deleteMutation.mutateAsync(deleteTarget.id)
      if (detailItem?.id === deleteTarget.id) {
        setDetailItem(null)
      }
    },
  })

  return (
    <div className="page-stack">
      <div className="page-header-row">
        <div>
          <h2 className="section-title">Master Data Pemasok (Supplier)</h2>
          <p className="section-subtitle">
            Kelola direktori importir, distributor resmi, dan pemasok alat teknik
            untuk penerimaan Barang Masuk.
          </p>
        </div>
        <Button variant="primary" size="md" onClick={openAddModal}>
          <Plus size={16} />
          <span>Tambah Supplier</span>
        </Button>
      </div>


      <Card>
        <CardContent className="filter-bar-content">
          <form
            onSubmit={(e) => {
              e.preventDefault()
              setSearchQuery(searchInput.trim())
              setPage(1)
            }}
            className="filter-search-form"
          >
            <div className="search-input-wrapper">
              <Search size={16} className="search-input-icon" />
              <input
                type="text"
                className="ui-input search-input-with-icon"
                placeholder="Cari kode supplier, nama kontak, perusahaan, kota, telepon, atau email..."
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
              />
            </div>
            <Button type="submit" variant="secondary" size="md">
              Cari
            </Button>
            {searchQuery && (
              <Button
                type="button"
                variant="ghost"
                size="md"
                onClick={() => {
                  setSearchInput('')
                  setSearchQuery('')
                  setPage(1)
                }}
              >
                Reset
              </Button>
            )}
          </form>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <div className="card-header-split">
            <div>
              <CardTitle>Daftar Pemasok ({meta?.total ?? 0})</CardTitle>
              <CardDescription>
                Pemasok yang pernah digunakan pada transaksi penerimaan barang
                tidak dapat dihapus demi keutuhan jejak audit.
              </CardDescription>
            </div>
          </div>
        </CardHeader>
        <CardContent className="table-card-content">
          {isLoading ? (
            <div className="empty-state-box">Memuat data pemasok...</div>
          ) : isError ? (
            <div className="empty-state-box text-danger">
              Gagal memuat pemasok:{' '}
              {error instanceof Error ? error.message : 'Kesalahan jaringan'}
            </div>
          ) : suppliers.length === 0 ? (
            <div className="empty-state-box">
              <Truck size={30} className="text-muted" />
              <div className="empty-state-title">Belum Ada Data Supplier</div>
              <p className="empty-state-desc">
                Tambahkan pemasok / prinsipal peralatan teknik untuk pencatatan
                pembelian dan barang masuk.
              </p>
              <Button variant="primary" size="sm" onClick={openAddModal}>
                <Plus size={15} />
                <span>Tambah Supplier</span>
              </Button>
            </div>
          ) : (
            <>
              <div className="data-table-wrapper">
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>Kode</th>
                      <th>Nama Kontak / Sales</th>
                      <th>Perusahaan Pemasok</th>
                      <th>Kota</th>
                      <th>Telepon &amp; Email</th>
                      <th>Transaksi</th>
                      <th>Aksi</th>
                    </tr>
                  </thead>
                  <tbody>
                    {suppliers.map((s) => (
                      <tr key={s.id}>
                        <td>
                          <code className="sku-code">{s.code}</code>
                        </td>
                        <td>
                          <strong className="product-name-primary">{s.name}</strong>
                        </td>
                        <td>
                          {s.company_name ? (
                            <span className="company-cell">
                              <Building2 size={13} className="text-muted" />
                              <span>{s.company_name}</span>
                            </span>
                          ) : (
                            <span className="text-muted">-</span>
                          )}
                        </td>
                        <td>{s.city || <span className="text-muted">-</span>}</td>
                        <td>
                          <div className="contact-cell">
                            <span>{s.phone || '-'}</span>
                            {s.email && (
                              <span className="product-name-sub">{s.email}</span>
                            )}
                          </div>
                        </td>
                        <td>
                          <Badge
                            variant={
                              s.transaction_count > 0 ? 'primary' : 'neutral'
                            }
                          >
                            {s.transaction_count} trx
                          </Badge>
                        </td>
                        <td>
                          <div className="table-actions">
                            <Button
                              variant="ghost"
                              size="sm"
                              title="Detail Supplier"
                              onClick={() => setDetailItem(s)}
                            >
                              <Eye size={15} />
                            </Button>
                            <Button
                              variant="ghost"
                              size="sm"
                              title="Edit Supplier"
                              onClick={() => openEditModal(s)}
                            >
                              <Pencil size={15} />
                            </Button>
                            <Button
                              variant="ghost"
                              size="sm"
                              title={
                                s.transaction_count > 0
                                  ? 'Supplier memiliki histori transaksi'
                                  : 'Hapus Supplier'
                              }
                              onClick={() => void handleDelete(s)}
                            >
                              <Trash2 size={15} className="text-danger" />
                            </Button>
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              <div className="pagination-bar">
                <div className="pagination-info">
                  Halaman <strong>{meta?.page ?? 1}</strong> dari{' '}
                  <strong>{meta?.total_pages ?? 1}</strong> ({meta?.total ?? 0}{' '}
                  supplier)
                </div>
                <div className="pagination-controls">
                  <select
                    aria-label="Baris per halaman"
                    className="ui-select pagination-select"
                    value={perPage}
                    onChange={(e) => {
                      setPerPage(Number(e.target.value))
                      setPage(1)
                    }}
                  >
                    <option value={10}>10 / halaman</option>
                    <option value={25}>25 / halaman</option>
                    <option value={50}>50 / halaman</option>
                  </select>
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={(meta?.page ?? 1) <= 1}
                    onClick={() => setPage((p) => Math.max(1, p - 1))}
                  >
                    <ChevronLeft size={15} />
                    <span>Sebelumnya</span>
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    disabled={(meta?.page ?? 1) >= (meta?.total_pages ?? 1)}
                    onClick={() => setPage((p) => p + 1)}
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

      {/* Modal Tambah / Edit Supplier */}
      <Modal
        isOpen={modalOpen}
        onClose={() => setModalOpen(false)}
        title={
          editingItem
            ? `Edit Supplier — ${editingItem.code}`
            : 'Tambah Supplier Baru'
        }
        size="lg"
      >
        <form onSubmit={handleSubmit} className="modal-form">
          {formError && (
            <div className="feedback-banner feedback-banner-error">
              <div className="feedback-banner-content">
                <AlertTriangle size={16} />
                <span>{formError}</span>
              </div>
            </div>
          )}

          <div className="form-grid-2">
            <div className="form-field">
              <label className="form-label" htmlFor="supp-code">
                Kode Supplier <span className="required-mark">*</span>
              </label>
              <input
                id="supp-code"
                type="text"
                className="ui-input font-mono"
                placeholder="Contoh: SUPP-001"
                value={formState.code}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, code: e.target.value.toUpperCase() }))
                }
                required
              />
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="supp-name">
                Nama Kontak / PIC <span className="required-mark">*</span>
              </label>
              <input
                id="supp-name"
                type="text"
                className="ui-input"
                placeholder="Contoh: Hendra Wijaya"
                value={formState.name}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, name: e.target.value }))
                }
                required
              />
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="supp-company">
                Nama Perusahaan Pemasok
              </label>
              <input
                id="supp-company"
                type="text"
                className="ui-input"
                placeholder="Contoh: PT Valveindo Teknik Mandiri"
                value={formState.company_name}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, company_name: e.target.value }))
                }
              />
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="supp-city">
                Kota
              </label>
              <input
                id="supp-city"
                type="text"
                className="ui-input"
                placeholder="Contoh: Jakarta / Surabaya"
                value={formState.city}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, city: e.target.value }))
                }
              />
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="supp-phone">
                Nomor Telepon
              </label>
              <input
                id="supp-phone"
                type="text"
                className="ui-input"
                placeholder="Contoh: 021-6230999 / 0811987654"
                value={formState.phone}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, phone: e.target.value }))
                }
              />
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="supp-email">
                Alamat Email
              </label>
              <input
                id="supp-email"
                type="email"
                className="ui-input"
                placeholder="Contoh: sales@valveindo.co.id"
                value={formState.email}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, email: e.target.value }))
                }
              />
            </div>

            <div className="form-field form-field-full">
              <label className="form-label" htmlFor="supp-addr">
                Alamat Gudang / Kantor Pemasok
              </label>
              <textarea
                id="supp-addr"
                rows={2}
                className="ui-textarea"
                placeholder="Alamat lengkap kantor atau gudang prinsipal..."
                value={formState.address}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, address: e.target.value }))
                }
              />
            </div>

            <div className="form-field form-field-full">
              <label className="form-label" htmlFor="supp-notes">
                Catatan Pemasok
              </label>
              <textarea
                id="supp-notes"
                rows={2}
                className="ui-textarea"
                placeholder="Lini produk utama, lead time pengiriman, nomor rekening, dll..."
                value={formState.notes}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, notes: e.target.value }))
                }
              />
            </div>
          </div>

          <div className="modal-footer">
            <Button
              variant="outline"
              onClick={() => setModalOpen(false)}
              disabled={createMutation.isPending || updateMutation.isPending}
            >
              Batal
            </Button>
            <Button
              type="submit"
              variant="primary"
              disabled={createMutation.isPending || updateMutation.isPending}
            >
              {createMutation.isPending || updateMutation.isPending
                ? 'Menyimpan...'
                : 'Simpan Supplier'}
            </Button>
          </div>
        </form>
      </Modal>

      {/* Modal Detail Supplier */}
      <Modal
        isOpen={Boolean(detailItem)}
        onClose={() => setDetailItem(null)}
        title={detailItem ? `Detail Supplier — ${detailItem.code}` : 'Detail Supplier'}
        subtitle={detailItem?.company_name || detailItem?.name}
        size="md"
      >
        {detailItem && (
          <div className="detail-stack">
            <div className="detail-grid">
              <div className="detail-item">
                <span className="detail-label">Kode Supplier</span>
                <span className="detail-val font-mono">{detailItem.code}</span>
              </div>
              <div className="detail-item">
                <span className="detail-label">Nama Kontak / PIC</span>
                <span className="detail-val">{detailItem.name}</span>
              </div>
              <div className="detail-item">
                <span className="detail-label">Perusahaan</span>
                <span className="detail-val">{detailItem.company_name || '-'}</span>
              </div>
              <div className="detail-item">
                <span className="detail-label">Kota</span>
                <span className="detail-val">{detailItem.city || '-'}</span>
              </div>
              <div className="detail-item">
                <span className="detail-label">Telepon</span>
                <span className="detail-val">{detailItem.phone || '-'}</span>
              </div>
              <div className="detail-item">
                <span className="detail-label">Email</span>
                <span className="detail-val">{detailItem.email || '-'}</span>
              </div>
              <div className="detail-item detail-item-full">
                <span className="detail-label">Riwayat Transaksi</span>
                <span className="detail-val">
                  {detailItem.transaction_count} transaksi tercatat
                </span>
              </div>
              <div className="detail-item detail-item-full">
                <span className="detail-label">Alamat Lengkap</span>
                <span className="detail-val">{detailItem.address || '-'}</span>
              </div>
              <div className="detail-item detail-item-full">
                <span className="detail-label">Catatan</span>
                <span className="detail-val">{detailItem.notes || '-'}</span>
              </div>
              <div className="detail-item detail-item-full">
                <span className="detail-label">Terakhir Diperbarui</span>
                <span className="detail-val">
                  {formatTimestamp(detailItem.updated_at)}
                </span>
              </div>
            </div>

            <div className="modal-footer">
              <Button
                variant="outline"
                onClick={() => {
                  const target = detailItem
                  setDetailItem(null)
                  openEditModal(target)
                }}
              >
                <Pencil size={14} />
                <span>Edit Supplier</span>
              </Button>
              <Button variant="primary" onClick={() => setDetailItem(null)}>
                Tutup
              </Button>
            </div>
          </div>
        )}
      </Modal>

    </div>
  )
}
