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
  Users,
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
  useCreateCustomer,
  useCustomers,
  useDeleteCustomer,
  useUpdateCustomer,
} from '../hooks/use-master'
import { formatTimestamp } from '../lib/utils'
import type { Customer, CustomerPayload } from '../types/api'

const INITIAL_CUSTOMER_FORM: CustomerPayload = {
  code: '',
  name: '',
  company_name: '',
  address: '',
  city: '',
  phone: '',
  email: '',
  tax_number: '',
  notes: '',
}

export function CustomersPage() {
  const [searchInput, setSearchInput] = useState('')
  const [searchQuery, setSearchQuery] = useState('')
  const [page, setPage] = useState(1)
  const [perPage, setPerPage] = useState(10)

  const [modalOpen, setModalOpen] = useState(false)
  const [editingItem, setEditingItem] = useState<Customer | null>(null)
  const [formState, setFormState] = useState<CustomerPayload>(INITIAL_CUSTOMER_FORM)
  const [formError, setFormError] = useState<string | null>(null)

  const [detailItem, setDetailItem] = useState<Customer | null>(null)

  const {
    data: customersRes,
    isLoading,
    isError,
    error,
  } = useCustomers({ search: searchQuery, page, per_page: perPage })

  const createMutation = useCreateCustomer()
  const updateMutation = useUpdateCustomer()
  const deleteMutation = useDeleteCustomer()

  const customers = customersRes?.data ?? []
  const meta = customersRes?.meta

  const openAddModal = () => {
    setEditingItem(null)
    setFormState(INITIAL_CUSTOMER_FORM)
    setFormError(null)
    setModalOpen(true)
  }

  const openEditModal = (item: Customer) => {
    setEditingItem(item)
    setFormState({
      code: item.code,
      name: item.name,
      company_name: item.company_name,
      address: item.address,
      city: item.city,
      phone: item.phone,
      email: item.email,
      tax_number: item.tax_number,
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
      setFormError('Kode pelanggan wajib diisi.')
      return
    }
    if (!name) {
      setFormError('Nama pelanggan wajib diisi.')
      return
    }

    const payload: CustomerPayload = {
      code,
      name,
      company_name: formState.company_name.trim(),
      address: formState.address.trim(),
      city: formState.city.trim(),
      phone: formState.phone.trim(),
      email: formState.email.trim(),
      tax_number: formState.tax_number.trim(),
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
      void showError(err, 'Gagal menyimpan data pelanggan.')
    }
  }

  const handleDelete = (deleteTarget: Customer) => confirmAction({
    title: 'Hapus Data Customer',
    text: deleteTarget.transaction_count > 0
      ? `Customer "${deleteTarget.name}" (${deleteTarget.code}) memiliki ${deleteTarget.transaction_count} riwayat transaksi. Sistem tidak mengizinkan penghapusan customer yang sudah pernah bertransaksi.`
      : `Apakah Anda yakin ingin menghapus customer "${deleteTarget.name}" (${deleteTarget.code})?`,
    confirmButtonText: 'Hapus Customer',
    failureMessage: 'Gagal menghapus pelanggan.',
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
          <h2 className="section-title">Master Data Pelanggan (Customer)</h2>
          <p className="section-subtitle">
            Kelola direktori pelanggan industri, kontraktor mekanikal-elektrikal,
            serta informasi NPWP dan kontak tujuan pengiriman barang.
          </p>
        </div>
        <Button variant="primary" size="md" onClick={openAddModal}>
          <Plus size={16} />
          <span>Tambah Customer</span>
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
                placeholder="Cari kode customer, nama PIC, nama perusahaan, kota, telepon, atau email..."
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
              <CardTitle>Daftar Pelanggan ({meta?.total ?? 0})</CardTitle>
              <CardDescription>
                Pelanggan yang sudah tercatat dalam histori transaksi dilindungi
                dari penghapusan permanen.
              </CardDescription>
            </div>
          </div>
        </CardHeader>
        <CardContent className="table-card-content">
          {isLoading ? (
            <div className="empty-state-box">Memuat data pelanggan...</div>
          ) : isError ? (
            <div className="empty-state-box text-danger">
              Gagal memuat pelanggan:{' '}
              {error instanceof Error ? error.message : 'Kesalahan jaringan'}
            </div>
          ) : customers.length === 0 ? (
            <div className="empty-state-box">
              <Users size={30} className="text-muted" />
              <div className="empty-state-title">Belum Ada Data Customer</div>
              <p className="empty-state-desc">
                Tambahkan data pelanggan B2B/industri untuk transaksi penjualan
                dan pengiriman barang.
              </p>
              <Button variant="primary" size="sm" onClick={openAddModal}>
                <Plus size={15} />
                <span>Tambah Customer</span>
              </Button>
            </div>
          ) : (
            <>
              <div className="data-table-wrapper">
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>Kode</th>
                      <th>Nama PIC / Kontak</th>
                      <th>Perusahaan</th>
                      <th>Kota</th>
                      <th>Telepon &amp; Email</th>
                      <th>NPWP</th>
                      <th>Transaksi</th>
                      <th>Aksi</th>
                    </tr>
                  </thead>
                  <tbody>
                    {customers.map((c) => (
                      <tr key={c.id}>
                        <td>
                          <code className="sku-code">{c.code}</code>
                        </td>
                        <td>
                          <strong className="product-name-primary">{c.name}</strong>
                        </td>
                        <td>
                          {c.company_name ? (
                            <span className="company-cell">
                              <Building2 size={13} className="text-muted" />
                              <span>{c.company_name}</span>
                            </span>
                          ) : (
                            <span className="text-muted">-</span>
                          )}
                        </td>
                        <td>{c.city || <span className="text-muted">-</span>}</td>
                        <td>
                          <div className="contact-cell">
                            <span>{c.phone || '-'}</span>
                            {c.email && (
                              <span className="product-name-sub">{c.email}</span>
                            )}
                          </div>
                        </td>
                        <td>
                          {c.tax_number || <span className="text-muted">-</span>}
                        </td>
                        <td>
                          <Badge
                            variant={
                              c.transaction_count > 0 ? 'primary' : 'neutral'
                            }
                          >
                            {c.transaction_count} trx
                          </Badge>
                        </td>
                        <td>
                          <div className="table-actions">
                            <Button
                              variant="ghost"
                              size="sm"
                              title="Detail Customer"
                              onClick={() => setDetailItem(c)}
                            >
                              <Eye size={15} />
                            </Button>
                            <Button
                              variant="ghost"
                              size="sm"
                              title="Edit Customer"
                              onClick={() => openEditModal(c)}
                            >
                              <Pencil size={15} />
                            </Button>
                            <Button
                              variant="ghost"
                              size="sm"
                              title={
                                c.transaction_count > 0
                                  ? 'Customer memiliki histori transaksi'
                                  : 'Hapus Customer'
                              }
                              onClick={() => void handleDelete(c)}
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
                  customer)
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

      {/* Modal Tambah / Edit Customer */}
      <Modal
        isOpen={modalOpen}
        onClose={() => setModalOpen(false)}
        title={
          editingItem
            ? `Edit Customer — ${editingItem.code}`
            : 'Tambah Customer Baru'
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
              <label className="form-label" htmlFor="cust-code">
                Kode Customer <span className="required-mark">*</span>
              </label>
              <input
                id="cust-code"
                type="text"
                className="ui-input font-mono"
                placeholder="Contoh: CUST-001"
                value={formState.code}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, code: e.target.value.toUpperCase() }))
                }
                required
              />
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="cust-name">
                Nama Kontak / Pelanggan <span className="required-mark">*</span>
              </label>
              <input
                id="cust-name"
                type="text"
                className="ui-input"
                placeholder="Contoh: Budi Santoso"
                value={formState.name}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, name: e.target.value }))
                }
                required
              />
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="cust-company">
                Nama Perusahaan
              </label>
              <input
                id="cust-company"
                type="text"
                className="ui-input"
                placeholder="Contoh: PT Petrokimia Nusantara"
                value={formState.company_name}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, company_name: e.target.value }))
                }
              />
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="cust-city">
                Kota
              </label>
              <input
                id="cust-city"
                type="text"
                className="ui-input"
                placeholder="Contoh: Surabaya / Gresik / Cikarang"
                value={formState.city}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, city: e.target.value }))
                }
              />
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="cust-phone">
                Nomor Telepon
              </label>
              <input
                id="cust-phone"
                type="text"
                className="ui-input"
                placeholder="Contoh: 031-3981234 / 08123456789"
                value={formState.phone}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, phone: e.target.value }))
                }
              />
            </div>

            <div className="form-field">
              <label className="form-label" htmlFor="cust-email">
                Alamat Email
              </label>
              <input
                id="cust-email"
                type="email"
                className="ui-input"
                placeholder="Contoh: procurement@perusahaan.co.id"
                value={formState.email}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, email: e.target.value }))
                }
              />
            </div>

            <div className="form-field form-field-full">
              <label className="form-label" htmlFor="cust-tax">
                Nomor NPWP (Tax Number)
              </label>
              <input
                id="cust-tax"
                type="text"
                className="ui-input"
                placeholder="Contoh: 01.234.567.8-091.000"
                value={formState.tax_number}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, tax_number: e.target.value }))
                }
              />
            </div>

            <div className="form-field form-field-full">
              <label className="form-label" htmlFor="cust-addr">
                Alamat Lengkap Pengiriman / Penagihan
              </label>
              <textarea
                id="cust-addr"
                rows={2}
                className="ui-textarea"
                placeholder="Alamat jalan, kawasan industri, dan kode pos..."
                value={formState.address}
                onChange={(e) =>
                  setFormState((s) => ({ ...s, address: e.target.value }))
                }
              />
            </div>

            <div className="form-field form-field-full">
              <label className="form-label" htmlFor="cust-notes">
                Catatan Pelanggan
              </label>
              <textarea
                id="cust-notes"
                rows={2}
                className="ui-textarea"
                placeholder="Catatan termin pembayaran, jam penerimaan gudang, dll..."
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
                : 'Simpan Customer'}
            </Button>
          </div>
        </form>
      </Modal>

      {/* Modal Detail Customer */}
      <Modal
        isOpen={Boolean(detailItem)}
        onClose={() => setDetailItem(null)}
        title={detailItem ? `Detail Customer — ${detailItem.code}` : 'Detail Customer'}
        subtitle={detailItem?.company_name || detailItem?.name}
        size="md"
      >
        {detailItem && (
          <div className="detail-stack">
            <div className="detail-grid">
              <div className="detail-item">
                <span className="detail-label">Kode Customer</span>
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
              <div className="detail-item">
                <span className="detail-label">Nomor NPWP</span>
                <span className="detail-val">{detailItem.tax_number || '-'}</span>
              </div>
              <div className="detail-item">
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
                <span>Edit Customer</span>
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
