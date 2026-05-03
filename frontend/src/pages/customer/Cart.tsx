import { useEffect, useState } from 'react';
import { api, type Cart as CartType } from '../../api';
import { Trash2 } from 'lucide-react';
import { useNavigate } from 'react-router-dom';

export function Cart() {
  const [cart, setCart] = useState<CartType | null>(null);
  const [loading, setLoading] = useState(true);
  const navigate = useNavigate();

  const fetchCart = async () => {
    try {
      const res = await api.getCart();
      if (res.success && res.data) {
        setCart(res.data);
      }
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchCart();
  }, []);

  const handleUpdate = async (productId: string, quantity: number) => {
    if (quantity < 1) return;
    await api.updateCartItem(productId, { quantity });
    fetchCart();
  };

  const handleRemove = async (productId: string) => {
    await api.removeFromCart(productId);
    fetchCart();
  };

  const handleCheckout = async () => {
    try {
      const res = await api.createOrder();
      if (res.success) {
        await api.clearCart();
        alert('Order placed successfully!');
        navigate('/orders');
      } else {
        alert(res.error || 'Checkout failed');
      }
    } catch (e) {
      alert('Checkout failed');
    }
  };

  if (loading) return <div className="container py-16 text-center">Loading cart...</div>;

  return (
    <div className="container py-16">
      <h1 className="text-2xl mb-6">Your Cart</h1>
      {(!cart || !cart.items || cart.items.length === 0) ? (
        <p className="text-secondary">Your cart is empty.</p>
      ) : (
        <div className="grid sm:grid-cols-1 grid-cols-3 gap-8">
          <div className="col-span-2 flex" style={{ flexDirection: 'column', gap: '1rem' }}>
            {cart.items.map(item => (
              <div key={item.product_id} className="card flex items-center justify-between">
                <div>
                  <h3 className="font-bold">{item.name}</h3>
                  <p className="text-secondary">${item.price.toFixed(2)}</p>
                </div>
                <div className="flex items-center gap-4">
                  <input 
                    type="number" 
                    value={item.quantity} 
                    onChange={e => handleUpdate(item.product_id, Number(e.target.value))}
                    style={{ width: '60px' }}
                  />
                  <button style={{ color: 'var(--error-color)' }} onClick={() => handleRemove(item.product_id)}>
                    <Trash2 size={20} />
                  </button>
                </div>
              </div>
            ))}
          </div>
          <div>
            <div className="card">
              <h3 className="text-xl mb-4">Order Summary</h3>
              <div className="flex justify-between mb-4 font-bold">
                <span>Total</span>
                <span>${cart.total.toFixed(2)}</span>
              </div>
              <button className="btn btn-primary" style={{ width: '100%' }} onClick={handleCheckout}>
                Proceed to Checkout
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
