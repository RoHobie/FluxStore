import { useEffect, useState } from 'react';
import { api, type Product } from '../../api';
import { ProductCard } from '../../components/ProductCard';

export function Home() {
  const [products, setProducts] = useState<Product[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    const fetchProducts = async () => {
      try {
        const res = await api.getProducts();
        if (res.success && res.data) {
          setProducts(res.data.products || []);
        } else {
          setError(res.error || 'Failed to load products');
        }
      } catch (err) {
        setError('An error occurred while fetching products.');
      } finally {
        setLoading(false);
      }
    };
    fetchProducts();
  }, []);

  const handleAddToCart = async (id: string) => {
    try {
      const res = await api.addToCart({ product_id: id, quantity: 1 });
      if (res.success) {
        alert('Added to cart!');
      } else {
        alert(res.error || 'Failed to add to cart.');
      }
    } catch (e) {
      alert('Failed to add to cart. Please log in.');
    }
  };

  return (
    <div className="container py-16">
      <div className="text-center mb-8">
        <h1 className="text-2xl mb-4">Welcome to FluxStore</h1>
        <p className="text-secondary">Minimalist e-commerce experience.</p>
      </div>
      
      {loading ? (
        <p className="text-center text-secondary">Loading products...</p>
      ) : error ? (
        <p className="text-center" style={{color: 'var(--error-color)'}}>{error}</p>
      ) : (
        <div className="grid grid-cols-4 gap-4">
          {products.map(p => (
            <ProductCard key={p.id} product={p} onAdd={handleAddToCart} />
          ))}
          {products.length === 0 && (
            <div className="col-span-4 text-center text-secondary py-8">
              No products found.
            </div>
          )}
        </div>
      )}
    </div>
  );
}
