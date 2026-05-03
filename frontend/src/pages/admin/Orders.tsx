import { useEffect, useState } from 'react';
import { api, type Order } from '../../api';

export function ManageOrders() {
  const [orders, setOrders] = useState<Order[]>([]);
  const [loading, setLoading] = useState(true);

  const fetchOrders = async () => {
    try {
      const res = await api.adminGetOrders();
      if (res.success && res.data) setOrders(res.data);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchOrders(); }, []);

  const handleStatusChange = async (id: string, status: string) => {
    await api.adminUpdateOrder(id, status);
    fetchOrders();
  };

  if (loading) return <div className="container py-16 text-center">Loading...</div>;

  return (
    <div className="container py-16">
      <h1 className="text-2xl mb-6">Manage Orders</h1>
      <div className="card" style={{overflowX: 'auto'}}>
        <table style={{width: '100%', textAlign: 'left', borderCollapse: 'collapse'}}>
          <thead>
            <tr style={{borderBottom: '1px solid var(--border-color)'}}>
              <th className="py-4">Order ID</th>
              <th className="py-4">Total</th>
              <th className="py-4">Date</th>
              <th className="py-4">Status</th>
            </tr>
          </thead>
          <tbody>
            {orders.map(o => (
              <tr key={o.id} style={{borderBottom: '1px solid var(--border-color)'}}>
                <td className="py-4">#{o.id.slice(0,8)}...</td>
                <td className="py-4">${o.total.toFixed(2)}</td>
                <td className="py-4">{new Date(o.created_at).toLocaleDateString()}</td>
                <td className="py-4">
                  <select 
                    value={o.status} 
                    onChange={e => handleStatusChange(o.id, e.target.value)}
                    style={{padding: '0.25rem', borderRadius: '4px', width: 'auto'}}
                  >
                    <option value="pending">Pending</option>
                    <option value="confirmed">Confirmed</option>
                    <option value="shipped">Shipped</option>
                    <option value="delivered">Delivered</option>
                    <option value="cancelled">Cancelled</option>
                  </select>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
