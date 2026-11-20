import { lazy, Suspense } from 'react'
import { QueryClientProvider } from '@tanstack/react-query'
import { BrowserRouter, Route, Routes } from 'react-router-dom'
import { AppLayout } from './layouts/app-layout'
import { queryClient } from './lib/query-client'
import { BrandsPage } from './pages/brands-page'
import { CategoriesPage } from './pages/categories-page'
import { CustomersPage } from './pages/customers-page'
import { DiagnosticsPage } from './pages/diagnostics-page'
import { ModulePlaceholderPage } from './pages/module-placeholder-page'
import { ProductsPage } from './pages/products-page'
import { SuppliersPage } from './pages/suppliers-page'

const DashboardPage = lazy(() => import('./pages/dashboard-page').then(module => ({ default: module.DashboardPage })))

const inboundTransactionPlaceholder = (
  <ModulePlaceholderPage
    title="Transaksi Barang Masuk (Inbound / Goods Receipt)"
    stage="Tahap 4 — Modul Transaksi & Mutasi Stok"
    description="Pencatatan penerimaan peralatan teknik dari pemasok (Supplier) yang akan menambah stok produk secara atomik beserta registrasi Serial Number."
    plannedFeatures={[
      'Pembuatan dokumen Barang Masuk terhubung ke Master Supplier dan Katalog Produk',
      'Penambahan stok otomatis melalui mekanisme mutasi stok atomik (stock_logs)',
      'Pencatatan Serial Number unik global untuk produk berserial seperti Flowmeter',
    ]}
  />
)

const outboundTransactionPlaceholder = (
  <ModulePlaceholderPage
    title="Transaksi Barang Keluar (Outbound / Delivery Order)"
    stage="Tahap 4 — Modul Transaksi & Mutasi Stok"
    description="Pencatatan pengeluaran peralatan teknik kepada pelanggan (Customer) dengan validasi ketersediaan stok dan pemilihan Serial Number."
    plannedFeatures={[
      'Pembuatan dokumen Barang Keluar terhubung ke Master Customer dan Katalog Produk',
      'Validasi stok cukup (mencegah stok negatif) dan pengurangan stok atomik',
      'Snapshot harga jual & spesifikasi produk pada saat transaksi selesai',
    ]}
  />
)

export function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <Routes>
          <Route element={<AppLayout />}>
            <Route index element={<Suspense fallback={<p role="status">Memuat dashboard...</p>}><DashboardPage /></Suspense>} />
            <Route path="katalog" element={<ProductsPage />} />
            <Route path="catalog" element={<ProductsPage />} />
            <Route path="products" element={<ProductsPage />} />
            <Route path="kategori" element={<CategoriesPage />} />
            <Route path="categories" element={<CategoriesPage />} />
            <Route path="brand" element={<BrandsPage />} />
            <Route path="brands" element={<BrandsPage />} />
            <Route path="customer" element={<CustomersPage />} />
            <Route path="customers" element={<CustomersPage />} />
            <Route path="supplier" element={<SuppliersPage />} />
            <Route path="suppliers" element={<SuppliersPage />} />
            <Route path="transaksi" element={inboundTransactionPlaceholder} />
            <Route path="transactions" element={inboundTransactionPlaceholder} />
            <Route path="transaksi/masuk" element={inboundTransactionPlaceholder} />
            <Route path="transaksi/keluar" element={outboundTransactionPlaceholder} />
            <Route path="spesifikasi" element={<ProductsPage />} />
            <Route path="specifications" element={<ProductsPage />} />
            <Route path="diagnostik" element={<DiagnosticsPage />} />
            <Route path="diagnostics" element={<DiagnosticsPage />} />
            <Route
              path="*"
              element={
                <ModulePlaceholderPage
                  title="Halaman Tidak Ditemukan (404)"
                  stage="Navigasi SPA"
                  description="Rute yang Anda akses tidak terdaftar pada aplikasi klien, namun berhasil ditangani oleh SPA Fallback pada server Go."
                  plannedFeatures={[
                    'Gunakan menu sidebar di sebelah kiri untuk kembali ke modul utama',
                    'Pastikan URL yang dimasukkan sesuai dengan struktur navigasi sistem',
                  ]}
                />
              }
            />
          </Route>
        </Routes>
      </BrowserRouter>
    </QueryClientProvider>
  )
}

export default App
