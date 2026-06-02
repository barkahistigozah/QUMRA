import { useMemo, useState, type ReactNode } from 'react'

import { addCartItem, cartSubtotal, removeCartItem, updateCartQuantity } from '../../lib/cart'
import type { CartItem } from '../../lib/types'
import { CartContext, type CartContextValue } from '../../hooks/cartContext'

const storageKey = 'qumra-cart-v1'

export function CartProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<CartItem[]>(() => readStoredCart())
  const value = useMemo<CartContextValue>(() => {
    const persist = (nextItems: CartItem[]) => {
      window.localStorage.setItem(storageKey, JSON.stringify(nextItems))
      setItems(nextItems)
    }

    return {
      addItem: (item) => persist(addCartItem(items, item)),
      clearCart: () => persist([]),
      itemCount: items.reduce((total, item) => total + item.quantity, 0),
      items,
      removeItem: (productID) => persist(removeCartItem(items, productID)),
      subtotal: cartSubtotal(items),
      updateQuantity: (productID, quantity) => persist(updateCartQuantity(items, productID, quantity)),
    }
  }, [items])

  return <CartContext.Provider value={value}>{children}</CartContext.Provider>
}

function readStoredCart(): CartItem[] {
  try {
    const raw = window.localStorage.getItem(storageKey)
    if (!raw) {
      return []
    }
    const parsed = JSON.parse(raw)
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}
