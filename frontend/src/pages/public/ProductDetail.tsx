import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { api, type Product } from '../../api';
import { Package } from 'lucide-react';

export function ProductDetail() {
  const { id } = useParams();
  const [product, setProduct] = useState<Product | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [quantity, setQuantity] = useState(1);

  useEffect(() => {
    const fetchProduct = async () => {
      if (!id) return;
      try {
        const res = await api.getProduct(id);
        if (res.success && res.data) {
          setProduct(res.data);
        } else {
          setError(res.error || 'Failed to load product');
        }
      } catch (err) {
        setError('An error occurred while fetching the product.');
      } finally {
        setLoading(false);
      }
    };
    fetchProduct();
  }, [id]);

  const handleAddToCart = async () => {
    if (!product) return;
    try {
      const res = await api.addToCart({ product_id: product.id, quantity });
      if (res.success) {
        alert('Added to cart!');
      } else {
        alert(res.error || 'Failed to add to cart.');
      }
    } catch (e) {
      alert('Failed to add to cart. Please log in.');
    }
  };

  if (loading) return <div className="container py-16 text-center">Loading...</div>;
  if (error || !product) return <div className="container py-16 text-center" style={{color: 'var(--error-color)'}}>{error || 'Product not found'}</div>;

  return (
    <div className="container py-16">
      <div className="grid grid-cols-2 gap-8">
        <div className="aspect-square rounded flex items-center justify-center text-secondary" style={{backgroundColor: 'var(--dot-color)'}}>
          <Package size={120} />
        </div>
        <div>
          <h1 className="text-2xl mb-4">{product.name}</h1>
          <p className="text-secondary mb-6">{product.description}</p>
          <p className="text-xl font-bold mb-6">${product.price.toFixed(2)}</p>
          <div className="flex items-center gap-4 mb-6">
            <input 
              type="number" 
              min="1" 
              max={product.stock}
              value={quantity} 
              onChange={e => setQuantity(Number(e.target.value))}
              style={{ width: '80px' }}
            />
            <span className="text-sm text-secondary">{product.stock} in stock</span>
          </div>
          <button className="btn btn-primary" onClick={handleAddToCart} disabled={product.stock === 0}>
            Add to Cart
          </button>
        </div>
      </div>
    </div>
  );
}
