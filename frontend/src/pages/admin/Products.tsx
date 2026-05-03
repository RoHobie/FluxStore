import { useEffect, useState } from 'react';
import { api, type Product } from '../../api';
import { Modal } from '../../components/Modal';

export function ManageProducts() {
  const [products, setProducts] = useState<Product[]>([]);
  const [loading, setLoading] = useState(true);
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [formData, setFormData] = useState({ name: '', description: '', price: 0, stock: 0 });

  const fetchProducts = async () => {
    try {
      const res = await api.getProducts();
      if (res.success && res.data) setProducts(res.data.products || []);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchProducts(); }, []);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    await api.createProduct(formData);
    setIsModalOpen(false);
    fetchProducts();
  };

  const handleDelete = async (id: string) => {
    if (confirm('Are you sure?')) {
      await api.deleteProduct(id);
      fetchProducts();
    }
  };

  if (loading) return <div className="container py-16 text-center">Loading...</div>;

  return (
    <div className="container py-16">
      <div className="flex justify-between items-center mb-6">
        <h1 className="text-2xl">Manage Products</h1>
        <button className="btn btn-primary" onClick={() => setIsModalOpen(true)}>Add Product</button>
      </div>
      <div className="card" style={{overflowX: 'auto'}}>
        <table style={{width: '100%', textAlign: 'left', borderCollapse: 'collapse'}}>
          <thead>
            <tr style={{borderBottom: '1px solid var(--border-color)'}}>
              <th className="py-4">Name</th>
              <th className="py-4">Price</th>
              <th className="py-4">Stock</th>
              <th className="py-4 text-right">Actions</th>
            </tr>
          </thead>
          <tbody>
            {products.map(p => (
              <tr key={p.id} style={{borderBottom: '1px solid var(--border-color)'}}>
                <td className="py-4">{p.name}</td>
                <td className="py-4">${p.price.toFixed(2)}</td>
                <td className="py-4">{p.stock}</td>
                <td className="py-4 text-right">
                  <button style={{color: 'var(--error-color)'}} onClick={() => handleDelete(p.id)}>Delete</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <Modal isOpen={isModalOpen} onClose={() => setIsModalOpen(false)} title="Add Product">
        <form onSubmit={handleCreate} className="flex" style={{flexDirection: 'column', gap: '1rem'}}>
          <input placeholder="Name" required value={formData.name} onChange={e => setFormData({...formData, name: e.target.value})} />
          <textarea placeholder="Description" value={formData.description} onChange={e => setFormData({...formData, description: e.target.value})} />
          <input type="number" placeholder="Price" step="0.01" required value={formData.price} onChange={e => setFormData({...formData, price: Number(e.target.value)})} />
          <input type="number" placeholder="Stock" required value={formData.stock} onChange={e => setFormData({...formData, stock: Number(e.target.value)})} />
          <button type="submit" className="btn btn-primary mt-4">Save Product</button>
        </form>
      </Modal>
    </div>
  );
}
