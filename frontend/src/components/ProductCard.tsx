import { Package } from 'lucide-react';
import { Link } from 'react-router-dom';
import type { Product } from '../api';

export function ProductCard({ product, onAdd }: { product: Product, onAdd: (id: string) => void }) {
  return (
    <div className="card flex" style={{flexDirection: 'column'}}>
      <Link to={`/products/${product.id}`} style={{textDecoration: 'none', color: 'inherit', display: 'flex', flexDirection: 'column', flexGrow: 1}}>
        <div className="aspect-square mb-4 rounded flex items-center justify-center text-secondary" style={{backgroundColor: 'var(--dot-color)', height: '200px'}}>
          <Package size={48} />
        </div>
        <h3 className="font-bold">{product.name}</h3>
        <p className="text-secondary mb-4 flex-grow">{product.description}</p>
        <p className="font-bold mb-4">${product.price.toFixed(2)}</p>
      </Link>
      <button className="btn btn-outline" style={{width: '100%'}} onClick={() => onAdd(product.id)}>
        Add to Cart
      </button>
    </div>
  );
}
