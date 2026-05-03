import { Link } from 'react-router-dom';
import { Package, ShoppingBag } from 'lucide-react';
import { useAuth } from '../../AuthContext';

export function Dashboard() {
  const { user } = useAuth();
  
  if (!user || user.role !== 'admin') {
    return <div className="container py-16 text-center" style={{color: 'var(--error-color)'}}>Access Denied</div>;
  }

  return (
    <div className="container py-16">
      <h1 className="text-2xl mb-6">Admin Dashboard</h1>
      <div className="grid md:grid-cols-2 gap-8">
        <Link to="/admin/products" className="card flex items-center justify-between" style={{textDecoration: 'none', color: 'inherit'}}>
          <div>
            <h3 className="text-xl font-bold mb-2">Manage Products</h3>
            <p className="text-secondary">Add, edit, or remove products from the catalog.</p>
          </div>
          <Package size={48} className="text-secondary" />
        </Link>
        <Link to="/admin/orders" className="card flex items-center justify-between" style={{textDecoration: 'none', color: 'inherit'}}>
          <div>
            <h3 className="text-xl font-bold mb-2">Manage Orders</h3>
            <p className="text-secondary">View customer orders and update their statuses.</p>
          </div>
          <ShoppingBag size={48} className="text-secondary" />
        </Link>
      </div>
    </div>
  );
}
