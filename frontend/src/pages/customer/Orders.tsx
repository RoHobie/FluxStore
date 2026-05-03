import { useEffect, useState } from 'react';
import { api, type Order } from '../../api';

export function Orders() {
  const [orders, setOrders] = useState<Order[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const fetchOrders = async () => {
      try {
        const res = await api.getOrders();
        if (res.success && res.data) {
          setOrders(res.data);
        }
      } catch (err) {
        console.error(err);
      } finally {
        setLoading(false);
      }
    };
    fetchOrders();
  }, []);

  if (loading) return <div className="container py-16 text-center">Loading orders...</div>;

  return (
    <div className="container py-16">
      <h1 className="text-2xl mb-6">Your Orders</h1>
      {(!orders || orders.length === 0) ? (
        <p className="text-secondary">You have no past orders.</p>
      ) : (
        <div className="flex" style={{ flexDirection: 'column', gap: '1rem' }}>
          {orders.map(order => (
            <div key={order.id} className="card flex justify-between items-center">
              <div>
                <p className="font-bold mb-1">Order #{order.id.slice(0, 8)}...</p>
                <p className="text-sm text-secondary">Placed on {new Date(order.created_at).toLocaleDateString()}</p>
              </div>
              <div className="text-right">
                <p className="font-bold mb-1">${order.total.toFixed(2)}</p>
                <span style={{
                  padding: '0.25rem 0.5rem', 
                  borderRadius: '999px', 
                  fontSize: '0.75rem', 
                  backgroundColor: 'var(--dot-color)',
                  textTransform: 'uppercase'
                }}>
                  {order.status}
                </span>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
