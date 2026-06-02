import { describe, expect, it } from 'vitest'

import { addCartItem, cartSubtotal, removeCartItem, updateCartQuantity } from './cart'
import type { CartItem } from './types'

const houseBlend: CartItem = {
  id: '550e8400-e29b-41d4-a716-446655440000',
  name: 'QUMRA House Blend',
  price: 85000,
  quantity: 1,
  slug: 'qumra-house-blend',
  stock: 4,
}

describe('cart helpers', () => {
  it('adds products and merges duplicate cart items without exceeding stock', () => {
    const cart = addCartItem([], houseBlend)
    const updated = addCartItem(cart, { ...houseBlend, quantity: 9 })

    expect(updated).toHaveLength(1)
    expect(updated[0].quantity).toBe(4)
  })

  it('updates quantity within stock and removes items', () => {
    const cart = addCartItem([], { ...houseBlend, quantity: 3 })

    expect(updateCartQuantity(cart, houseBlend.id, 2)[0].quantity).toBe(2)
    expect(updateCartQuantity(cart, houseBlend.id, 99)[0].quantity).toBe(4)
    expect(removeCartItem(cart, houseBlend.id)).toEqual([])
  })

  it('calculates subtotal from backend product prices', () => {
    const cart = addCartItem([], { ...houseBlend, quantity: 2 })

    expect(cartSubtotal(cart)).toBe(170000)
  })
})
