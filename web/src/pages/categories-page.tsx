import {
  AlertTriangle,
  FolderTree,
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
  useCategories,
  useCreateCategory,
  useDeleteCategory,
  useUpdateCategory,
} from '../hooks/use-master'
import { formatTimestamp } from '../lib/utils'
import type { Category } from '../types/api'

export function CategoriesPage() {
  const [searchInput, setSearchInput] = useState('')
  const [searchQuery, setSearchQuery] = useState('')

  const [modalOpen, setModalOpen] = useState(false)
  const [editingItem, setEditingItem] = useState<Category | null>(null)
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [formError, setFormError] = useState<string | null>(null)


  const { data: categoriesRes, isLoading, isError, error } = useCategories(searchQuery)
  const createMutation = useCreateCategory()
  const updateMutation = useUpdateCategory()
  const deleteMutation = useDeleteCategory()

  const categories = categoriesRes?.data ?? []

  const openAddModal = () => {
    setEditingItem(null)
    setName('')
    setDescription('')
    setFormError(null)
    setModalOpen(true)
  }

  const openEditModal = (item: Category) => {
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
      setFormError('Nama kategori wajib diisi.')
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
      void showError(err, 'Gagal menyimpan kategori.')
    }
  }

  const handleDelete = (deleteTarget: Category) => confirmAction({
    title: 'Hapus Kategori Produk',
    text: deleteTarget.product_count > 0
      ? `Kategori "${deleteTarget.name}" saat ini terhubung ke ${deleteTarget.product_count} produk. Sistem akan menolak penghapusan kategori yang masih digunakan.`
      : `Apakah Anda yakin ingin menghapus kategori "${deleteTarget.name}"?`,
    confirmButtonText: 'Hapus Kategori',
    failureMessage: 'Gagal menghapus kategori.',
    run: async () => {
      await deleteMutation.mutateAsync(deleteTarget.id)
    },
  })

  return (
    <div className="page-stack">
      <div className="page-header-row">
        <div>
          <h2 className="section-title">Master Kategori Produk</h2>
          <p className="section-subtitle">
            Klasifikasi peralatan teknik seperti Flowmeter, Valve, Pressure Gauge,
            Pipa, Fitting, dan Instrumentasi.
          </p>
        </div>
        <Button variant="primary" size="md" onClick={openAddModal}>
          <Plus size={16} />
          <span>Tambah Kategori</span>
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
                placeholder="Cari nama atau deskripsi kategori..."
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
              <CardTitle>Daftar Kategori ({categories.length})</CardTitle>
              <CardDescription>
                Kategori yang sedang digunakan oleh produk tidak dapat dihapus demi
                menjaga integritas referensi katalog.
              </CardDescription>
            </div>
          </div>
        </CardHeader>
        <CardContent className="table-card-content">
          {isLoading ? (
            <div className="empty-state-box">Memuat daftar kategori...</div>
          ) : isError ? (
            <div className="empty-state-box text-danger">
              Gagal memuat kategori:{' '}
              {error instanceof Error ? error.message : 'Kesalahan jaringan'}
            </div>
          ) : categories.length === 0 ? (
            <div className="empty-state-box">
              <FolderTree size={30} className="text-muted" />
              <div className="empty-state-title">Belum Ada Kategori</div>
              <p className="empty-state-desc">
                Tambahkan kategori seperti Flowmeter, Valve, Pressure Gauge, Pipa,
                atau Fitting.
              </p>
              <Button variant="primary" size="sm" onClick={openAddModal}>
                <Plus size={15} />
                <span>Tambah Kategori</span>
              </Button>
            </div>
          ) : (
            <div className="data-table-wrapper">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>Nama Kategori</th>
                    <th>Deskripsi</th>
                    <th>Jumlah Produk</th>
                    <th>Diperbarui</th>
                    <th>Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {categories.map((cat) => (
                    <tr key={cat.id}>
                      <td>
                        <strong className="product-name-primary">{cat.name}</strong>
                      </td>
                      <td>
                        {cat.description || <span className="text-muted">-</span>}
                      </td>
                      <td>
                        <Badge
                          variant={cat.product_count > 0 ? 'primary' : 'neutral'}
                        >
                          {cat.product_count} produk
                        </Badge>
                      </td>
                      <td>{formatTimestamp(cat.updated_at)}</td>
                      <td>
                        <div className="table-actions">
                          <Button
                            variant="ghost"
                            size="sm"
                            title="Edit Kategori"
                            onClick={() => openEditModal(cat)}
                          >
                            <Pencil size={15} />
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            title={
                              cat.product_count > 0
                                ? 'Kategori sedang digunakan produk'
                                : 'Hapus Kategori'
                            }
                            onClick={() => void handleDelete(cat)}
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
        title={editingItem ? 'Edit Kategori Produk' : 'Tambah Kategori Produk'}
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
            <label className="form-label" htmlFor="cat-name">
              Nama Kategori <span className="required-mark">*</span>
            </label>
            <input
              id="cat-name"
              type="text"
              className="ui-input"
              placeholder="Contoh: Flowmeter / Industrial Valve"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
            />
          </div>

          <div className="form-field">
            <label className="form-label" htmlFor="cat-desc">
              Deskripsi
            </label>
            <textarea
              id="cat-desc"
              rows={3}
              className="ui-textarea"
              placeholder="Keterangan singkat cakupan produk pada kategori ini..."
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
                : 'Simpan Kategori'}
            </Button>
          </div>
        </form>
      </Modal>

    </div>
  )
}
