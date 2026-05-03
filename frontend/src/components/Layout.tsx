import { Link } from 'react-router-dom';
import { ShoppingCart, User, LogOut } from 'lucide-react';
import { useAuth } from '../AuthContext';
import type { ReactNode } from 'react';

export function Layout({ children }: { children: ReactNode }) {
  const { user, logout } = useAuth();

  return (
    <div className="app-wrapper flex" style={{flexDirection: 'column', minHeight: '100vh'}}>
      <header style={{ borderBottom: '1px solid var(--border-color)', background: 'var(--card-bg)' }}>
        <div className="container py-4 flex items-center justify-between">
          <Link to="/" className="text-xl font-bold">FluxStore.</Link>
          <nav className="flex items-center gap-4">
            {user?.role === 'admin' && (
              <Link to="/admin" className="text-sm font-bold hover:text-primary" style={{textDecoration: 'none'}}>Admin Dashboard</Link>
            )}
            {user ? (
              <div className="flex items-center gap-4">
                <span className="text-sm text-secondary">Hi, {user.name}</span>
                <Link to="/orders" className="text-sm text-secondary hover:text-primary" style={{textDecoration: 'none'}}>Orders</Link>
                <button onClick={logout} className="btn btn-outline" style={{padding: '0.25rem 0.75rem'}}>
                  <LogOut size={16} /> Logout
                </button>
              </div>
            ) : (
              <Link to="/login" className="btn btn-outline"><User size={18} /> Login</Link>
            )}
            <Link to="/cart" className="btn btn-primary" style={{textDecoration: 'none'}}>
              <ShoppingCart size={18} /> Cart
            </Link>
          </nav>
        </div>
      </header>
      <main style={{flexGrow: 1}}>
        {children}
      </main>
    </div>
  );
}
