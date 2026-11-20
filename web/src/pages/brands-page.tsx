import {
  AlertTriangle,
  Award,
  Pencil,
  Plus,
  Search,
  Trash2,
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
  useBrands,
  useCreateBrand,
  useDeleteBrand,
  useUpdateBrand,
} from '../hooks/use-master'
import { formatTimestamp } from '../lib/utils'
import type { Brand } from '../types/api'

export function BrandsPage() {
  const [searchInput, setSearchInput] = useState('')
  const [searchQuery, setSearchQuery] = useState('')

  const [modalOpen, setModalOpen] = useState(false)
  const [editingItem, setEditingItem] = useState<Brand | null>(null)
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [formError, setFormError] = useState<string | null>(null)


  const { data: brandsRes, isLoading, isError, error } = useBrands(searchQuery)
  const createMutation = useCreateBrand()
  const updateMutation = useUpdateBrand()
  const deleteMutation = useDeleteBrand()

  const brands = brandsRes?.data ?? []

  const openAddModal = () => {
    setEditingItem(null)
    setName('')
    setDescription('')
    setFormError(null)
    setModalOpen(true)
  }

  const openEditModal = (item: Brand) => {
    setEditingItem(item)
    setName(item.name)
    setDescription(item.description)
    setFormError(null)
    setModalOpen(true)
  }

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setFormError(null)

    const trimmedName = name.trim()
    if (!trimmedName) {
      setFormError('Nama brand / merek wajib diisi.')
      return
    }

    try {
      if (editingItem) {
        await updateMutation.mutateAsync({
          id: editingItem.id,
          payload: { name: trimmedName, description: description.trim() },
        })
      } else {
        await createMutation.mutateAsync({
          name: trimmedName,
          description: description.trim(),
        })
      }
      setModalOpen(false)
      void showSuccess()
    } catch (err) {
      void showError(err, 'Gagal menyimpan brand.')
    }
  }

  const handleDelete = (deleteTarget: Brand) => confirmAction({
    title: 'Hapus Brand Produk',
    text: deleteTarget.product_count > 0
      ? `Brand "${deleteTarget.name}" saat ini digunakan oleh ${deleteTarget.product_count} produk. Sistem tidak mengizinkan penghapusan brand yang sedang digunakan.`
      : `Apakah Anda yakin ingin menghapus brand "${deleteTarget.name}"?`,
    confirmButtonText: 'Hapus Brand',
    failureMessage: 'Gagal menghapus brand.',
    run: async () => {
      await deleteMutation.mutateAsync(deleteTarget.id)
    },
  })

  return (
    <div className="page-stack">
      <div className="page-header-row">
        <div>
          <h2 className="section-title">Master Brand / Merek Produk</h2>
          <p className="section-subtitle">
            Kelola daftar prinsipal dan merek pabrikan alat teknik seperti Tokico,
            Kitz, Yoshitake, Wika, Itron, atau Asahi.
          </p>
        </div>
        <Button variant="primary" size="md" onClick={openAddModal}>
          <Plus size={16} />
          <span>Tambah Brand</span>
        </Button>
      </div>


      <Card>
        <CardContent className="filter-bar-content">
          <form
            onSubmit={(e) => {
              e.preventDefault()
              setSearchQuery(searchInput.trim())
            }}
            className="filter-search-form"
          >
            <div className="search-input-wrapper">
              <Search size={16} className="search-input-icon" />
              <input
                type="text"
                className="ui-input search-input-with-icon"
                placeholder="Cari nama atau keterangan brand..."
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
              <CardTitle>Daftar Brand / Merek ({brands.length})</CardTitle>
              <CardDescription>
                Brand yang sudah terhubung dengan produk di katalog dilindungi dari
                penghapusan.
              </CardDescription>
            </div>
          </div>
        </CardHeader>
        <CardContent className="table-card-content">
          {isLoading ? (
            <div className="empty-state-box">Memuat daftar brand...</div>
          ) : isError ? (
            <div className="empty-state-box text-danger">
              Gagal memuat brand:{' '}
              {error instanceof Error ? error.message : 'Kesalahan jaringan'}
            </div>
          ) : brands.length === 0 ? (
            <div className="empty-state-box">
              <Award size={30} className="text-muted" />
              <div className="empty-state-title">Belum Ada Brand Terdaftar</div>
              <p className="empty-state-desc">
                Tambahkan brand peralatan teknik untuk digunakan pada katalog produk.
              </p>
              <Button variant="primary" size="sm" onClick={openAddModal}>
                <Plus size={15} />
                <span>Tambah Brand</span>
              </Button>
            </div>
          ) : (
            <div className="data-table-wrapper">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>Nama Brand / Merek</th>
                    <th>Deskripsi / Negara Asal</th>
                    <th>Jumlah Produk</th>
                    <th>Diperbarui</th>
                    <th>Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {brands.map((b) => (
                    <tr key={b.id}>
                      <td>
                        <strong className="product-name-primary">{b.name}</strong>
                      </td>
                      <td>
                        {b.description || <span className="text-muted">-</span>}
                      </td>
                      <td>
                        <Badge variant={b.product_count > 0 ? 'primary' : 'neutral'}>
                          {b.product_count} produk
                        </Badge>
                      </td>
                      <td>{formatTimestamp(b.updated_at)}</td>
                      <td>
                        <div className="table-actions">
                          <Button
                            variant="ghost"
                            size="sm"
                            title="Edit Brand"
                            onClick={() => openEditModal(b)}
                          >
                            <Pencil size={15} />
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            title={
                              b.product_count > 0
                                ? 'Brand sedang digunakan produk'
                                : 'Hapus Brand'
                            }
                            onClick={() => void handleDelete(b)}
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
          )}
        </CardContent>
      </Card>

      <Modal
        isOpen={modalOpen}
        onClose={() => setModalOpen(false)}
        title={editingItem ? 'Edit Brand Produk' : 'Tambah Brand Produk'}
        size="sm"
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

          <div className="form-field">
            <label className="form-label" htmlFor="brand-name">
              Nama Brand / Merek <span className="required-mark">*</span>
            </label>
            <input
              id="brand-name"
              type="text"
              className="ui-input"
              placeholder="Contoh: Tokico / Kitz / Wika"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
            />
          </div>

          <div className="form-field">
            <label className="form-label" htmlFor="brand-desc">
              Deskripsi
            </label>
            <textarea
              id="brand-desc"
              rows={3}
              className="ui-textarea"
              placeholder="Keterangan pabrikan, spesialisasi lini, atau negara asal..."
              value={description}
              onChange={(e) => setDescription(e.target.value)}
            />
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
                : 'Simpan Brand'}
            </Button>
          </div>
        </form>
      </Modal>

    </div>
  )
}
