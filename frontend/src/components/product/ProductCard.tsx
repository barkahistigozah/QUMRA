import { ArrowUpRight, ShoppingCart } from 'lucide-react'
import { Link } from 'react-router-dom'

import { useCart } from '../../hooks/useCart'
import { productToCartItem } from '../../lib/cart'
import { formatRupiah, getPrimaryCategory } from '../../lib/catalog'
import type { Product } from '../../lib/types'

type ProductCardProps = {
  product: Product
}

export function ProductCard({ product }: ProductCardProps) {
  const { addItem } = useCart()

  return (
    <article className="product-card">
      <div className="product-art">
        {product.imageUrl ? (
          <img src={product.imageUrl} alt={product.imageAlt || product.name} />
        ) : (
          product.name.slice(0, 1)
        )}
      </div>
      <div className="product-meta">
        <span className="tag">{getPrimaryCategory(product)}</span>
        <span className="tag">{product.sizeLabel || 'QUMRA pack'}</span>
      </div>
      <h3>{product.name}</h3>
      <p>{product.description}</p>
      <p className="muted">{product.tastingNotes}</p>
      <div className="price-row">
        <span className="price">{formatRupiah(product.price)}</span>
        <div className="product-actions">
          <button
            className="brutal-button"
            disabled={product.stock <= 0}
            onClick={() => addItem(productToCartItem(product))}
            type="button"
          >
            <ShoppingCart data-icon="inline-start" />
            Add
          </button>
          <Link className="brutal-button secondary" to={`/products/${product.slug}`}>
            Detail
            <ArrowUpRight data-icon="inline-end" />
          </Link>
        </div>
      </div>
    </article>
  )
}
