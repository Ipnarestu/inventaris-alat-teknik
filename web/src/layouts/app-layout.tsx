import { Menu } from 'lucide-react'
import { useState } from 'react'
import { Outlet, useLocation } from 'react-router-dom'
import { MAIN_NAV_ITEMS, Sidebar } from '../components/navigation/sidebar'

const ROUTE_ALIASES: Record<string, string> = {
  '/diagnostics': '/diagnostik',
  '/catalog': '/katalog',
  '/products': '/katalog',
  '/categories': '/kategori',
  '/brands': '/brand',
  '/customers': '/customer',
  '/suppliers': '/supplier',
  '/transactions': '/transaksi/masuk',
  '/transaksi': '/transaksi/masuk',
}

export function AppLayout() {
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const location = useLocation()

  const normalizedPath = ROUTE_ALIASES[location.pathname] ?? location.pathname

  const activeNav =
    MAIN_NAV_ITEMS.find((item) =>
      item.to === '/'
        ? normalizedPath === '/'
        : normalizedPath.startsWith(item.to),
    ) ?? MAIN_NAV_ITEMS[0]


  return (
    <div className="app-shell">
      <Sidebar
        isOpen={sidebarOpen}
        onClose={() => setSidebarOpen(false)}
      />

      <div className="app-main-wrapper">
        <header className="app-topbar">
          <div className="topbar-left">
            <button
              type="button"
              className="mobile-menu-trigger"
              onClick={() => setSidebarOpen(true)}
              aria-label="Buka navigasi"
            >
              <Menu size={20} />
            </button>
            <div>
              <div className="topbar-breadcrumb">
                <span>SISTEM DISTRIBUSI ALAT TEKNIK</span>
                <span className="topbar-sep">/</span>
                <span className="topbar-current">{activeNav.label}</span>
              </div>
              <h1 className="topbar-title">{activeNav.label}</h1>
            </div>
          </div>

        </header>

        <main className="app-content">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
