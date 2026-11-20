import { useState, type FormEvent, type ReactNode } from 'react'
import { ArrowDownUp, Boxes, CircleAlert, PackageMinus, PackageX, RefreshCw, Users, Wallet } from 'lucide-react'
import { Link } from 'react-router-dom'
import {
  Area, AreaChart, Bar, BarChart, CartesianGrid, Cell, Legend, Pie, PieChart,
  ResponsiveContainer, Tooltip, XAxis, YAxis,
} from 'recharts'
import { useQueryClient } from '@tanstack/react-query'
import { Button } from '../components/ui/button'
import { useBusinessQuery, type DateRange, type Group } from '../hooks/use-business-dashboard'
import { formatQuantity, formatRupiah } from '../lib/utils'
import './dashboard-page.css'

const jakartaClock = new Intl.DateTimeFormat('id-ID', {
  timeZone: 'Asia/Jakarta', dateStyle: 'medium', timeStyle: 'short',
})
const dayLabel = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', timeZone: 'UTC' })
const fullDate = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeZone: 'UTC' })
const monthLabel = new Intl.DateTimeFormat('id-ID', { month: 'short', year: 'numeric', timeZone: 'UTC' })
const compactNumber = new Intl.NumberFormat('id-ID', { notation: 'compact', maximumFractionDigits: 1 })
const count = new Intl.NumberFormat('id-ID')
const dateOnly = (date: Date) => date.toISOString().slice(0, 10)
const parseDate = (date: string) => new Date(date + 'T00:00:00Z')

const presets = [
  ['today', 'Hari ini'], ['7', '7 hari terakhir'], ['30', '30 hari terakhir'],
  ['this-month', 'Bulan ini'], ['last-month', 'Bulan sebelumnya'],
  ['3m', '3 bulan terakhir'], ['6m', '6 bulan terakhir'], ['12m', '12 bulan terakhir'],
  ['year', 'Tahun ini'], ['custom', 'Rentang khusus'],
]
const groups: { value: Group; label: string }[] = [
  { value: 'day', label: 'Harian' }, { value: 'week', label: 'Mingguan' },
  { value: 'month', label: 'Bulanan' }, { value: 'year', label: 'Tahunan' },
]

function jakartaToday() {
  const parts = new Intl.DateTimeFormat('en', {
    timeZone: 'Asia/Jakarta', year: 'numeric', month: '2-digit', day: '2-digit',
  }).formatToParts(new Date())
  return ['year', 'month', 'day'].map(type => parts.find(part => part.type === type)?.value).join('-')
}

function presetRange(preset: string): DateRange {
  const today = jakartaToday()
  const start = parseDate(today)
  const year = start.getUTCFullYear()
  const month = start.getUTCMonth()
  if (preset === 'today') return { from: today, to: today }
  if (preset === 'last-month') {
    return { from: dateOnly(new Date(Date.UTC(year, month - 1, 1))), to: dateOnly(new Date(Date.UTC(year, month, 0))) }
  }
  if (preset === 'this-month') return { from: dateOnly(new Date(Date.UTC(year, month, 1))), to: today }
  if (preset === 'year') return { from: dateOnly(new Date(Date.UTC(year, 0, 1))), to: today }
  if (preset.endsWith('m')) {
    const targetMonth = month - Number(preset.slice(0, -1))
    const day = Math.min(start.getUTCDate(), new Date(Date.UTC(year, targetMonth + 1, 0)).getUTCDate())
    return { from: dateOnly(new Date(Date.UTC(year, targetMonth, day))), to: today }
  }
  start.setUTCDate(start.getUTCDate() - (Number(preset) - 1))
  return { from: dateOnly(start), to: today }
}

function chartDate(date: string, group: Group) {
  if (group === 'year') return date.slice(0, 4)
  return (group === 'month' ? monthLabel : dayLabel).format(parseDate(date))
}

function chartDates(range: DateRange, group: Group, existing: string[]) {
  const start = parseDate(range.from)
  if (group === 'week') start.setUTCDate(start.getUTCDate() - (start.getUTCDay() + 6) % 7)
  if (group === 'month' || group === 'year') start.setUTCDate(1)
  if (group === 'year') start.setUTCMonth(0)

  const dates: string[] = []
  while (dateOnly(start) <= range.to) {
    dates.push(dateOnly(start))
    // For very long daily ranges, use the observed dates to bound chart rendering.
    if (dates.length > 730) return existing
    if (group === 'year') start.setUTCFullYear(start.getUTCFullYear() + 1)
    else if (group === 'month') start.setUTCMonth(start.getUTCMonth() + 1)
    else start.setUTCDate(start.getUTCDate() + (group === 'week' ? 7 : 1))
  }
  return dates
}

type QueryState = { isPending: boolean; isError: boolean; refetch: () => unknown }

function Result({ query, empty, message, children }: {
  query: QueryState; empty?: boolean; message?: string; children: ReactNode
}) {
  if (query.isError) return (
    <div className="business-state" role="alert">
      <CircleAlert size={20} /> <p>Data gagal dimuat.</p>
      <Button size="sm" variant="outline" onClick={() => void query.refetch()}>Coba lagi</Button>
    </div>
  )
  if (query.isPending) return <div className="business-skeleton" role="status" aria-label="Memuat data" />
  if (empty) return <div className="business-state"><p>{message ?? 'Belum ada data pada periode ini.'}</p></div>
  return children
}

function Panel({ title, description, controls, children }: {
  title: string; description?: string; controls?: ReactNode; children: ReactNode
}) {
  return (
    <section className="business-card">
      <div className="business-panel-heading">
        <div>
          <h2>{title}</h2>
          {description && <p>{description}</p>}
        </div>
        {controls}
      </div>
      {children}
    </section>
  )
}

function Paging({ page, hasNext, setPage }: { page: number; hasNext: boolean; setPage: (page: number) => void }) {
  if (page === 1 && !hasNext) return null
  return (
    <div className="business-paging">
      <Button variant="outline" size="sm" disabled={page === 1} onClick={() => setPage(page - 1)}>Sebelumnya</Button>
      <span>Halaman {page}</span>
      <Button variant="outline" size="sm" disabled={!hasNext} onClick={() => setPage(page + 1)}>Berikutnya</Button>
    </div>
  )
}

function Table({ headers, label, children }: { headers: string[]; label: string; children: ReactNode }) {
  return (
    <div className="business-table-scroll" tabIndex={0} role="region" aria-label={label}>
      <table className="business-table">
        <thead><tr>{headers.map(header => <th key={header} scope="col">{header}</th>)}</tr></thead>
        <tbody>{children}</tbody>
      </table>
    </div>
  )
}

function ProductLink({ id, children }: { id: number; children: ReactNode }) {
  return <Link to={'/katalog?produk=' + id}>{children}</Link>
}

function RevenueChart({ range, group }: { range: DateRange; group: Group }) {
  const query = useBusinessQuery('revenue', { ...range, group })
  const rows = query.data?.data ?? []
  const dates = chartDates(range, group, rows.map(row => row.date))
  const amounts = new Map(rows.map(row => [row.date, row.revenue]))
  const data = dates.map(date => ({ date, revenue: amounts.get(date) ?? 0 }))
  return (
    <Panel title="Pendapatan penjualan" description="Subtotal barang keluar selesai. Nilai pembelian belum tersedia.">
      <Result query={query} empty={!rows.length} message="Belum ada item penjualan selesai pada periode ini.">
        <div className="business-chart">
          <ResponsiveContainer width="100%" height="100%" minWidth={0}>
            <AreaChart data={data} margin={{ left: 4, right: 14, top: 12 }}>
              <CartesianGrid vertical={false} stroke="#e2e8f0" strokeDasharray="4 4" />
              <XAxis dataKey="date" minTickGap={24} tickFormatter={date => chartDate(date, group)} />
              <YAxis width={76} tickFormatter={value => 'Rp ' + compactNumber.format(value)} />
              <Tooltip formatter={value => [formatRupiah(Number(value)), 'Pendapatan']}
                labelFormatter={value => fullDate.format(parseDate(String(value)))} />
              <Area type="linear" dataKey="revenue" stroke="#2563eb" strokeWidth={2.5} fill="#dbeafe" dot={data.length === 1} isAnimationActive={false} />
            </AreaChart>
          </ResponsiveContainer>
        </div>
      </Result>
    </Panel>
  )
}

function MovementChart({ range, group }: { range: DateRange; group: Group }) {
  const [unit, setUnit] = useState('')
  const query = useBusinessQuery('movement', { ...range, group })
  const rows = query.data?.data ?? []
  const units = [...new Set(rows.map(row => row.unit))].sort()
  const selected = units.includes(unit) ? unit : units[0]
  const items = rows.filter(row => row.unit === selected)
  const dates = chartDates(range, group, items.map(row => row.date))
  const points = new Map(items.map(row => [row.date, row]))
  const data = dates.map(date => points.get(date) ?? { date, incoming: 0, outgoing: 0 })
  return (
    <Panel title="Barang masuk & keluar" description="Kuantitas dari dokumen selesai, per satuan."
      controls={units.length > 0 && <select className="ui-select" aria-label="Satuan pergerakan" value={selected} onChange={event => setUnit(event.target.value)}>
        {units.map(option => <option key={option}>{option}</option>)}
      </select>}>
      <Result query={query} empty={!items.length} message="Belum ada item barang masuk atau keluar yang selesai.">
        <div className="business-chart">
          <ResponsiveContainer width="100%" height="100%" minWidth={0}>
            <BarChart data={data} margin={{ right: 14, top: 12 }}>
              <CartesianGrid vertical={false} stroke="#e2e8f0" strokeDasharray="4 4" />
              <XAxis dataKey="date" minTickGap={24} tickFormatter={date => chartDate(date, group)} />
              <YAxis width={48} tickFormatter={formatQuantity} />
              <Tooltip formatter={value => formatQuantity(Number(value)) + ' ' + selected}
                labelFormatter={value => fullDate.format(parseDate(String(value)))} />
              <Legend />
              <Bar dataKey="incoming" name="Barang masuk" fill="#2563eb" radius={[3, 3, 0, 0]} isAnimationActive={false} />
              <Bar dataKey="outgoing" name="Barang keluar" fill="#0f766e" radius={[3, 3, 0, 0]} isAnimationActive={false} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </Result>
    </Panel>
  )
}

const categoryColors = ['#2563eb', '#0f766e', '#334155', '#5b73a2', '#818cf8', '#0e7490']

function CategoryChart({ inventory }: { inventory: ReturnType<typeof useBusinessQuery<'inventory'>> }) {
  const rows = inventory.data?.data.distribution ?? []
  const total = rows.reduce((sum, row) => sum + row.count, 0)
  const share = (value: number) => new Intl.NumberFormat('id-ID', {
    style: 'percent', maximumFractionDigits: 1,
  }).format(value / total)
  return (
    <Panel title="Distribusi kategori" description="Komposisi produk aktif saat ini.">
      <Result query={inventory} empty={!total} message="Belum ada produk aktif untuk ditampilkan.">
        <div className="business-donut">
          <div className="business-donut-chart">
            <ResponsiveContainer width="100%" height="100%" minWidth={0}>
              <PieChart>
                <Pie data={rows} dataKey="count" nameKey="name" innerRadius="58%" outerRadius="86%" isAnimationActive={false}>
                  {rows.map((row, index) => <Cell key={index} fill={categoryColors[index % categoryColors.length]} name={row.name} />)}
                </Pie>
                <Tooltip formatter={value => count.format(Number(value)) + ' produk (' + share(Number(value)) + ')'} />
              </PieChart>
            </ResponsiveContainer>
            <div className="business-donut-total"><strong>{count.format(total)}</strong><span>produk aktif</span></div>
          </div>
          <ul className="business-breakdown" aria-label="Jumlah dan persentase per kategori">
            {rows.map((row, index) => (
              <li key={index}><i style={{ background: categoryColors[index % categoryColors.length] }} />
                <span>{row.name}</span><strong>{count.format(row.count)}</strong><span>{share(row.count)}</span></li>
            ))}
          </ul>
        </div>
      </Result>
    </Panel>
  )
}

function TopProducts({ range }: { range: DateRange }) {
  const [page, setPage] = useState(1)
  const [unit, setUnit] = useState('')
  const query = useBusinessQuery('top-products', { ...range, page: String(page), unit })
  const result = query.data?.data
  return (
    <Panel title="Produk terlaris" description="Peringkat berdasarkan kuantitas barang keluar selesai."
      controls={result && result.units.length > 0 && <select className="ui-select" aria-label="Satuan produk terlaris"
        value={result.unit} onChange={event => { setUnit(event.target.value); setPage(1) }}>
        {result.units.map(option => <option key={option}>{option}</option>)}
      </select>}>
      <Result query={query} empty={!result?.items.length} message="Belum ada produk terjual pada periode ini.">
        <Table label="Produk terlaris" headers={['Rank', 'SKU', 'Produk', 'Kategori', 'Terjual', 'Satuan']}>
          {result?.items.map((row, index) => (
            <tr key={row.id}><td>{(page - 1) * 8 + index + 1}</td><td>{row.sku}</td>
              <td><ProductLink id={row.id}>{row.name}</ProductLink></td><td>{row.category || '—'}</td>
              <td>{formatQuantity(row.quantity)}</td><td>{row.unit}</td></tr>
          ))}
        </Table>
      </Result>
      <Paging page={page} hasNext={result?.has_next ?? false} setPage={setPage} />
    </Panel>
  )
}

function StockList({ empty }: { empty: boolean }) {
  const [page, setPage] = useState(1)
  const query = useBusinessQuery('stock', { status: empty ? 'empty' : 'low', page: String(page) })
  const result = query.data?.data
  const title = empty ? 'Stok kosong' : 'Stok menipis'
  return (
    <Panel title={title} description={empty ? 'Produk aktif dengan stok nol atau kurang.' : 'Produk aktif dengan stok positif hingga batas minimum.'}>
      <Result query={query} empty={!result?.items.length} message={'Tidak ada produk aktif berstatus ' + title.toLowerCase() + '.'}>
        <Table label={title} headers={['SKU', 'Produk', 'Stok', 'Minimum', 'Satuan', 'Status']}>
          {result?.items.map(row => (
            <tr key={row.id}><td>{row.sku}</td><td><ProductLink id={row.id}>{row.name}</ProductLink></td>
              <td>{formatQuantity(row.current)}</td><td>{formatQuantity(row.minimum)}</td><td>{row.unit}</td>
              <td><span className={empty ? 'business-critical' : 'business-warning'}>{empty ? 'Kosong' : 'Menipis'}</span></td></tr>
          ))}
        </Table>
      </Result>
      <Paging page={page} hasNext={result?.has_next ?? false} setPage={setPage} />
    </Panel>
  )
}

const statusLabels = { COMPLETED: 'Selesai', DRAFT: 'Draft', CANCELLED: 'Dibatalkan' }

function LatestTransactions({ range }: { range: DateRange }) {
  const [page, setPage] = useState(1)
  const query = useBusinessQuery('transactions', { ...range, page: String(page) })
  const result = query.data?.data
  return (
    <Panel title="Transaksi terbaru" description="Dokumen barang masuk dan keluar dalam periode terpilih.">
      <Result query={query} empty={!result?.items.length} message="Belum ada dokumen transaksi pada periode ini.">
        <Table label="Transaksi terbaru" headers={['Nomor transaksi', 'Tanggal', 'Jenis', 'Customer / Supplier', 'Item', 'Total', 'Status']}>
          {result?.items.map(row => (
            <tr key={row.id}><td>{row.number}</td><td>{fullDate.format(parseDate(row.date))}</td>
              <td>{row.type === 'IN' ? 'Barang masuk' : 'Barang keluar'}</td><td>{row.partner || '—'}</td>
              <td>{count.format(row.items)}</td><td>{formatRupiah(row.total)}</td>
              <td><span className={row.status === 'COMPLETED' ? 'business-positive' : row.status === 'CANCELLED' ? 'business-critical' : 'business-warning'}>
                {statusLabels[row.status]}
              </span></td></tr>
          ))}
        </Table>
      </Result>
      <Paging page={page} hasNext={result?.has_next ?? false} setPage={setPage} />
    </Panel>
  )
}

function KPI({ label, value, children, query, icon: Icon, tone = '' }: {
  label: string; value?: string; children?: ReactNode; query: QueryState; icon: typeof Boxes; tone?: string
}) {
  return (
    <section className={'business-card business-kpi ' + tone}>
      <div className="business-kpi-label"><h2>{label}</h2><span><Icon size={19} aria-hidden="true" /></span></div>
      <Result query={query}>
        <strong className="business-kpi-number">{value}</strong>
        {children && <div className="business-kpi-details">{children}</div>}
      </Result>
    </section>
  )
}

export function DashboardPage() {
  const client = useQueryClient()
  const [preset, setPreset] = useState('30')
  const [range, setRange] = useState(() => presetRange('30'))
  const [draft, setDraft] = useState(range)
  const [group, setGroup] = useState<Group>('day')
  const [dateError, setDateError] = useState('')
  const summary = useBusinessQuery('summary', range)
  const inventory = useBusinessQuery('inventory')
  const sales = summary.data?.data
  const stock = inventory.data?.data
  const checkedAt = summary.isError ? undefined : summary.data?.updated_at

  function changePreset(value: string) {
    setPreset(value)
    setDateError('')
    if (value === 'custom') {
      setDraft(range)
      return
    }
    const next = presetRange(value)
    setRange(next)
    setGroup(value.endsWith('m') || value === 'year' ? 'month' : 'day')
  }

  function applyRange(event: FormEvent) {
    event.preventDefault()
    if (![draft.from, draft.to].every(date => /^\d{4}-\d{2}-\d{2}$/.test(date) && date >= '0001-01-01' && date < '9999-01-01') || draft.from > draft.to) {
      setDateError('Tanggal akhir harus sama dengan atau setelah tanggal awal.')
      return
    }
    setDateError('')
    setRange(draft)
  }

  return (
    <div className="business-dashboard">
      <section className="business-header" aria-labelledby="business-title">
        <div>
          <h2 id="business-title">Ringkasan bisnis</h2>
          <p>Pantau penjualan, barang masuk, dan persediaan alat teknik.</p>
        </div>
        <Button variant="outline" size="sm" onClick={() => void client.invalidateQueries({ queryKey: ['business-dashboard'] })}>
          <RefreshCw size={15} /> Segarkan data
        </Button>
      </section>

      <div className="business-filters">
        <div className="business-filter-controls">
          <label>Periode
            <select className="ui-select" aria-label="Periode" value={preset} onChange={event => changePreset(event.target.value)}>
              {presets.map(([value, label]) => <option key={value} value={value}>{label}</option>)}
            </select>
          </label>
          <label>Interval grafik
            <select className="ui-select" aria-label="Interval grafik" value={group} onChange={event => setGroup(event.target.value as Group)}>
              {groups.map(option => <option key={option.value} value={option.value}>{option.label}</option>)}
            </select>
          </label>
          {preset === 'custom' && (
            <form className="business-date-form" onSubmit={applyRange}>
              <label>Dari<input className="ui-input" type="date" value={draft.from}
                onChange={event => setDraft({ ...draft, from: event.target.value })} required /></label>
              <label>Sampai<input className="ui-input" type="date" value={draft.to}
                onChange={event => setDraft({ ...draft, to: event.target.value })} required /></label>
              <Button type="submit" size="sm">Terapkan</Button>
            </form>
          )}
        </div>
        {dateError && <p className="business-critical" role="alert">{dateError}</p>}
        <p className="business-period">
          {fullDate.format(parseDate(range.from))} - {fullDate.format(parseDate(range.to))} &middot; Inklusif, WIB
          {checkedAt && <span>Data transaksi diperbarui {jakartaClock.format(new Date(checkedAt))} WIB</span>}
        </p>
      </div>

      <div className="business-kpis">
        <KPI label="Total pendapatan" value={sales && formatRupiah(sales.revenue)} query={summary} icon={Wallet} tone="tone-positive">
          <span>Barang keluar selesai</span>
        </KPI>
        <KPI label="Total transaksi" value={sales && count.format(sales.incoming + sales.outgoing)} query={summary} icon={ArrowDownUp}>
          {sales && <><span>Masuk <b>{count.format(sales.incoming)}</b></span><span>Keluar <b>{count.format(sales.outgoing)}</b></span>
            <span>Selesai <b>{count.format(sales.completed)}</b></span><span>Draft <b>{count.format(sales.draft)}</b></span>
            {sales.cancelled > 0 && <span>Dibatalkan <b>{count.format(sales.cancelled)}</b></span>}</>}
        </KPI>
        <KPI label="Produk aktif" value={stock && count.format(stock.active_products)} query={inventory} icon={Boxes}>
          {stock && <><span>Kategori <b>{count.format(stock.categories)}</b></span><span>Brand <b>{count.format(stock.brands)}</b></span></>}
        </KPI>
        <KPI label="Produk stok menipis" value={stock && count.format(stock.low_stock)} query={inventory} icon={PackageMinus} tone="tone-warning">
          <span>Stok positif hingga minimum</span>
        </KPI>
        <KPI label="Produk stok kosong" value={stock && count.format(stock.out_of_stock)} query={inventory} icon={PackageX} tone="tone-critical">
          <span>Produk aktif dengan stok nol atau kurang</span>
        </KPI>
        <KPI label="Mitra terdaftar" value={stock && count.format(stock.customers + stock.suppliers)} query={inventory} icon={Users}>
          {stock && <><span>Customer <b>{count.format(stock.customers)}</b></span><span>Supplier <b>{count.format(stock.suppliers)}</b></span></>}
          {sales && <span>Customer bertransaksi selesai <b>{count.format(sales.buying_customers)}</b></span>}
        </KPI>
      </div>

      <div className="business-grid">
        <RevenueChart range={range} group={group} />
        <MovementChart range={range} group={group} />
        <CategoryChart inventory={inventory} />
        <TopProducts key={range.from + range.to} range={range} />
      </div>
      <div className="business-grid business-stock">
        <StockList empty={false} />
        <StockList empty />
      </div>
      <LatestTransactions key={range.from + range.to} range={range} />
    </div>
  )
}
