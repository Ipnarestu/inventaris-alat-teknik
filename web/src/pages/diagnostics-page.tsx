import {
  AlertTriangle,
  CheckCircle2,
  Database,
  RefreshCw,
  Server,
  ShieldAlert,
  Terminal,
} from 'lucide-react'
import { useState } from 'react'
import { Badge } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '../components/ui/card'
import { useDatabaseDiagnostics } from '../hooks/use-database-diagnostics'
import { useProductsPlaceholder, useSystemHealth } from '../hooks/use-system'
import { ApiError, apiClient } from '../lib/api-client'
import { formatTimestamp } from '../lib/utils'

export function DiagnosticsPage() {
  const {
    data: health,
    isLoading: loadingHealth,
    isError: errorHealth,
    isFetching: fetchingHealth,
    refetch: refetchHealth,
  } = useSystemHealth()
  const {
    data: products,
    isLoading: loadingProducts,
    isError: errorProducts,
    isFetching: fetchingProducts,
    refetch: refetchProducts,
  } = useProductsPlaceholder()

  const diagnostics = useDatabaseDiagnostics()
  const db = diagnostics.data?.data

  const [notFoundProbe, setNotFoundProbe] = useState<{
    tested: boolean
    status?: number
    message?: string
  }>({ tested: false })

  async function handleTestApi404() {
    try {
      await apiClient.get('/endpoint-tidak-ada')
    } catch (err) {
      if (err instanceof ApiError) {
        setNotFoundProbe({
          tested: true,
          status: err.status,
          message: err.message,
        })
        return
      }
      setNotFoundProbe({
        tested: true,
        status: 500,
        message: 'Terjadi kesalahan tidak terduga',
      })
    }
  }

  return (
    <div className="page-stack">
      <div className="diagnostics-header-bar">
        <div>
          <h2 className="section-title">
            Diagnostik Infrastruktur &amp; Konfigurasi SQLite
          </h2>
          <p className="section-subtitle">
            Verifikasi langsung parameter database, kontrak endpoint REST, dan
            penanganan rute server Go.
          </p>
        </div>
        <Button
          variant="primary"
          onClick={() => {
            void refetchHealth()
            void refetchProducts()
            void diagnostics.refetch()
          }}
          disabled={fetchingHealth || fetchingProducts || diagnostics.isFetching}
        >
          <RefreshCw
            size={15}
            className={
              fetchingHealth || fetchingProducts || diagnostics.isFetching ? 'icon-spin' : undefined
            }
          />
          <span>Muat Ulang Telemetri</span>
        </Button>
      </div>

      {(errorHealth || errorProducts) && (
        <Card>
          <CardContent className="probe-result-banner">
            <AlertTriangle size={18} className="text-primary" />
            <span>
              Gagal menghubungi salah satu endpoint API. Pastikan server Go
              sedang aktif, lalu klik <strong>Muat Ulang Telemetri</strong>.
            </span>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader><CardTitle>Integritas dan skema database</CardTitle></CardHeader>
        <CardContent>
          {diagnostics.isPending && <p>Memuat hasil pemeriksaan...</p>}
          {diagnostics.isError && <p className="text-danger" role="alert">Pemeriksaan integritas tidak tersedia.</p>}
          {!diagnostics.isError && db && (
            <dl className="dashboard-facts">
              <dt>File SQLite</dt><dd>{db.path}</dd>
              <dt>Versi migration</dt><dd>{db.migration}</dd>
              <dt>Tabel / indeks / trigger</dt><dd>{db.tables} / {db.indexes} / {db.triggers}</dd>
              <dt>Integrity check</dt><dd>{db.integrity}</dd>
              <dt>Pelanggaran foreign key</dt><dd>{db.foreign_key_violations}</dd>
            </dl>
          )}
        </CardContent>
      </Card>

      <div className="diagnostics-grid">
        <Card>
          <CardHeader>
            <div className="card-header-split">
              <div>
                <CardTitle>Parameter Aktif SQLite (PRAGMA)</CardTitle>
                <CardDescription>
                  Dibaca langsung dari koneksi aktif <code>database/sql</code>{' '}
                  menggunakan driver <code>modernc.org/sqlite</code>.
                </CardDescription>
              </div>
              <Database size={20} className="text-primary" />
            </div>
          </CardHeader>
          <CardContent>
            {loadingHealth ? (
              <p className="section-subtitle">
                Memuat parameter PRAGMA dari database...
              </p>
            ) : (
              <div className="pragma-table-wrapper">
                <table className="pragma-table">
                  <thead>
                    <tr>
                      <th>Parameter PRAGMA</th>
                      <th>Target Arsitektur</th>
                      <th>Nilai Aktual</th>
                      <th>Status</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr>
                      <td>
                        <code>journal_mode</code>
                      </td>
                      <td>WAL</td>
                      <td>
                        <strong>
                          {health?.sqlite?.journal_mode?.toUpperCase() ?? '-'}
                        </strong>
                      </td>
                      <td>
                        <Badge
                          variant={
                            health?.sqlite?.journal_mode?.toLowerCase() ===
                            'wal'
                              ? 'success'
                              : 'warning'
                          }
                        >
                          {health?.sqlite?.journal_mode?.toLowerCase() === 'wal'
                            ? 'Terverifikasi'
                            : 'Periksa'}
                        </Badge>
                      </td>
                    </tr>
                    <tr>
                      <td>
                        <code>foreign_keys</code>
                      </td>
                      <td>ON (1)</td>
                      <td>
                        <strong>{health?.sqlite?.foreign_keys ?? '-'}</strong>
                      </td>
                      <td>
                        <Badge
                          variant={
                            health?.sqlite?.foreign_keys === 1
                              ? 'success'
                              : 'warning'
                          }
                        >
                          {health?.sqlite?.foreign_keys === 1
                            ? 'Terverifikasi'
                            : 'Periksa'}
                        </Badge>
                      </td>
                    </tr>
                    <tr>
                      <td>
                        <code>busy_timeout</code>
                      </td>
                      <td>5000 ms</td>
                      <td>
                        <strong>
                          {health?.sqlite?.busy_timeout
                            ? `${health.sqlite.busy_timeout} ms`
                            : '-'}
                        </strong>
                      </td>
                      <td>
                        <Badge
                          variant={
                            (health?.sqlite?.busy_timeout ?? 0) >= 5000
                              ? 'success'
                              : 'warning'
                          }
                        >
                          {(health?.sqlite?.busy_timeout ?? 0) >= 5000
                            ? 'Terverifikasi'
                            : 'Periksa'}
                        </Badge>
                      </td>
                    </tr>
                    <tr>
                      <td>
                        <code>synchronous</code>
                      </td>
                      <td>NORMAL (1)</td>
                      <td>
                        <strong>
                          {health?.sqlite?.synchronous === 1
                            ? '1 (NORMAL)'
                            : (health?.sqlite?.synchronous ?? '-')}
                        </strong>
                      </td>
                      <td>
                        <Badge
                          variant={
                            health?.sqlite?.synchronous === 1
                              ? 'success'
                              : 'warning'
                          }
                        >
                          {health?.sqlite?.synchronous === 1
                            ? 'Terverifikasi'
                            : 'Periksa'}
                        </Badge>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <div className="card-header-split">
              <div>
                <CardTitle>Pengujian Kontrak Routing &amp; JSON 404</CardTitle>
                <CardDescription>
                  Memastikan rute <code>/api/*</code> yang tidak valid
                  mengembalikan JSON 404, bukan fallback HTML.
                </CardDescription>
              </div>
              <Server size={20} className="text-primary" />
            </div>
          </CardHeader>
          <CardContent className="probe-stack">
            <div className="probe-item">
              <div className="probe-item-info">
                <span className="probe-endpoint">GET /api/health</span>
                <span className="probe-desc">
                  Pemeriksaan koneksi server &amp; PRAGMA SQLite
                </span>
              </div>
              <Badge
                variant={
                  errorHealth
                    ? 'danger'
                    : health?.status === 'ok'
                      ? 'success'
                      : 'warning'
                }
              >
                <CheckCircle2 size={13} />
                <span>
                  {loadingHealth
                    ? 'Memuat...'
                    : errorHealth
                      ? 'Error'
                      : '200 OK'}
                </span>
              </Badge>
            </div>

            <div className="probe-item">
              <div className="probe-item-info">
                <span className="probe-endpoint">GET /api/products</span>
                <span className="probe-desc">
                  Katalog produk (
                  {products?.meta.module_state ?? 'foundation'})
                </span>
              </div>
              <Badge
                variant={
                  errorProducts
                    ? 'danger'
                    : products?.status === 'ok'
                      ? 'success'
                      : 'warning'
                }
              >
                <CheckCircle2 size={13} />
                <span>
                  {loadingProducts
                    ? 'Memuat...'
                    : errorProducts
                      ? 'Error'
                      : '200 OK'}
                </span>
              </Badge>
            </div>

            <div className="probe-item">
              <div className="probe-item-info">
                <span className="probe-endpoint">
                  GET /api/endpoint-tidak-ada
                </span>
                <span className="probe-desc">
                  Verifikasi proteksi JSON 404 pada grup rute API
                </span>
              </div>
              <Button variant="outline" size="sm" onClick={handleTestApi404}>
                <ShieldAlert size={14} />
                <span>Uji JSON 404</span>
              </Button>
            </div>

            {notFoundProbe.tested && (
              <div className="probe-result-banner">
                <Badge
                  variant={notFoundProbe.status === 404 ? 'success' : 'danger'}
                >
                  HTTP {notFoundProbe.status}
                </Badge>
                <span>
                  Respons JSON: <strong>{notFoundProbe.message}</strong>
                </span>
              </div>
            )}

            <div className="probe-timestamp">
              Pembaruan terakhir server: {formatTimestamp(health?.timestamp)}
            </div>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <div className="card-header-split">
            <div>
              <CardTitle>Payload JSON Mentah dari Backend</CardTitle>
              <CardDescription>
                Transparansi respons API untuk memvalidasi komunikasi TanStack
                Query dengan backend Go.
              </CardDescription>
            </div>
            <Terminal size={18} className="text-primary" />
          </div>
        </CardHeader>
        <CardContent>
          <div className="json-inspector-grid">
            <div>
              <div className="json-label">GET /api/health</div>
              <pre className="json-pre">
                {JSON.stringify(health ?? { status: 'loading' }, null, 2)}
              </pre>
            </div>
            <div>
              <div className="json-label">GET /api/products</div>
              <pre className="json-pre">
                {JSON.stringify(products ?? { status: 'loading' }, null, 2)}
              </pre>
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
