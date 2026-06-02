import { createContext } from 'react'

import type { CartItem } from '../lib/types'

export type CartContextValue = {
  items: CartItem[]
  subtotal: number
  itemCount: number
  addItem: (item: CartItem) => void
  clearCart: () => void
  removeItem: (productID: string) => void
  updateQuantity: (productID: string, quantity: number) => void
}

export const CartContext = createContext<CartContextValue | undefined>(undefined)
