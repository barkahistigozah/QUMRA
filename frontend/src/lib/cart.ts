import type { CartItem, Product } from './types'

export function productToCartItem(product: Product, quantity = 1): CartItem {
  return {
    id: product.id,
    imageUrl: product.imageUrl,
    name: product.name,
    price: product.price,
    quantity,
    sizeLabel: product.sizeLabel,
    slug: product.slug,
    stock: product.stock,
  }
}

export function addCartItem(cart: CartItem[], item: CartItem): CartItem[] {
  const existing = cart.find((cartItem) => cartItem.id === item.id)
  if (!existing) {
    return [...cart, { ...item, quantity: clampQuantity(item.quantity, item.stock) }]
  }
  return cart.map((cartItem) =>
    cartItem.id === item.id
      ? {
          ...cartItem,
          quantity: clampQuantity(cartItem.quantity + item.quantity, cartItem.stock),
        }
      : cartItem,
  )
}

export function updateCartQuantity(cart: CartItem[], productID: string, quantity: number): CartItem[] {
  return cart.map((item) =>
    item.id === productID ? { ...item, quantity: clampQuantity(quantity, item.stock) } : item,
  )
}

export function removeCartItem(cart: CartItem[], productID: string): CartItem[] {
  return cart.filter((item) => item.id !== productID)
}

export function cartSubtotal(cart: CartItem[]) {
  return cart.reduce((total, item) => total + item.price * item.quantity, 0)
}

function clampQuantity(quantity: number, stock: number) {
  return Math.max(1, Math.min(Math.trunc(quantity), Math.max(stock, 1)))
}
