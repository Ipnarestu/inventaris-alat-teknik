import {
  Activity,
  ArrowDownLeft,
  ArrowUpRight,
  Award,
  Boxes,
  FolderTree,
  Gauge,
  LayoutDashboard,
  Truck,
  Users,
  Wrench,
  X,
} from 'lucide-react'
import { NavLink } from 'react-router-dom'
import { cn } from '../../lib/utils'
import { Badge } from '../ui/badge'

export interface NavItem {
  to: string
  label: string
  description: string
  icon: typeof LayoutDashboard
  status?: string
  group: 'MASTER DATA' | 'TRANSAKSI' | 'SISTEM'
}

export const MAIN_NAV_ITEMS: NavItem[] = [
  {
    to: '/',
    label: 'Dashboard',
    description: 'Penjualan, transaksi & stok',
    icon: LayoutDashboard,
    group: 'MASTER DATA',
  },
  {
    to: '/katalog',
    label: 'Katalog Produk',
    description: 'Flowmeter, valve, gauge, pipa & fitting',
    icon: Boxes,
    status: 'Aktif',
    group: 'MASTER DATA',
  },
  {
    to: '/kategori',
    label: 'Kategori',
    description: 'Klasifikasi lini produk teknik',
    icon: FolderTree,
    group: 'MASTER DATA',
  },
  {
    to: '/brand',
    label: 'Brand',
    description: 'Daftar prinsipal & merek pabrikan',
    icon: Award,
    group: 'MASTER DATA',
  },
  {
    to: '/customer',
    label: 'Customer',
    description: 'Direktori pelanggan industri & proyek',
    icon: Users,
    group: 'MASTER DATA',
  },
  {
    to: '/supplier',
    label: 'Supplier',
    description: 'Direktori pemasok & distributor resmi',
    icon: Truck,
    group: 'MASTER DATA',
  },
  {
    to: '/transaksi/masuk',
    label: 'Barang Masuk',
    description: 'Penerimaan stok dari supplier',
    icon: ArrowDownLeft,
    status: 'Tahap 4',
    group: 'TRANSAKSI',
  },
  {
    to: '/transaksi/keluar',
    label: 'Barang Keluar',
    description: 'Pengeluaran barang & penjualan customer',
    icon: ArrowUpRight,
    status: 'Tahap 4',
    group: 'TRANSAKSI',
  },
  {
    to: '/diagnostik',
    label: 'Diagnostik & Database',
    description: 'Telemetri SQLite WAL & endpoint LAN',
    icon: Activity,
    group: 'SISTEM',
  },
]

const NAV_GROUPS: Array<NavItem['group']> = ['MASTER DATA', 'TRANSAKSI', 'SISTEM']

interface SidebarProps {
  isOpen: boolean
  onClose: () => void
}

export function Sidebar({ isOpen, onClose }: SidebarProps) {
  return (
    <>
      {isOpen && (
        <div
          className="sidebar-backdrop"
          onClick={onClose}
          aria-hidden="true"
        />
      )}

      <aside
        className={cn('app-sidebar', isOpen && 'app-sidebar-open')}
        aria-label="Navigasi Utama"
      >
        <div className="sidebar-brand">
          <div className="sidebar-brand-icon">
            <Gauge size={20} strokeWidth={2.2} />
          </div>
          <div className="sidebar-brand-text">
            <span className="sidebar-brand-title">TEKNIK INVENTARIS</span>
            <span className="sidebar-brand-subtitle">
              Distribusi Instrumentasi &amp; Valve
            </span>
          </div>
          <button
            type="button"
            className="sidebar-close-btn"
            onClick={onClose}
            aria-label="Tutup menu navigasi"
          >
            <X size={18} />
          </button>
        </div>

        <nav className="sidebar-nav">
          {NAV_GROUPS.map((groupName) => {
            const items = MAIN_NAV_ITEMS.filter((i) => i.group === groupName)
            return (
              <div key={groupName} className="sidebar-group-block">
                <div className="sidebar-section-header">{groupName}</div>
                {items.map((item) => {
                  const Icon = item.icon
                  return (
                    <NavLink
                      key={item.to}
                      to={item.to}
                      end={item.to === '/'}
                      onClick={onClose}
                      className={({ isActive }) =>
                        cn('sidebar-link', isActive && 'sidebar-link-active')
                      }
                    >
                      <div className="sidebar-link-icon">
                        <Icon size={17} />
                      </div>
                      <div className="sidebar-link-body">
                        <div className="sidebar-link-row">
                          <span className="sidebar-link-label">{item.label}</span>
                          {item.status && (
                            <Badge variant="neutral" className="sidebar-link-badge">
                              {item.status}
                            </Badge>
                          )}
                        </div>
                        <span className="sidebar-link-desc">
                          {item.description}
                        </span>
                      </div>
                    </NavLink>
                  )
                })}
              </div>
            )
          })}
        </nav>

        <div className="sidebar-footer">
          <div className="sidebar-domain-box">
            <div className="sidebar-domain-header">
              <Wrench size={15} />
              <span>Cakupan Lini Produk</span>
            </div>
            <p className="sidebar-domain-list">
              Flowmeter &bull; Gate/Ball/Check Valve &bull; Pressure Gauge &bull;
              Pipa &amp; Fitting Industri
            </p>
          </div>

        </div>
      </aside>
    </>
  )
}
