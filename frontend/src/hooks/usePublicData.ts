import { useQuery } from '@tanstack/react-query'

import { getPageSections, getProduct, getProducts, getStore, type ProductQuery } from '../lib/api'

export function useStore() {
  return useQuery({
    queryKey: ['public-store'],
    queryFn: getStore,
  })
}

export function useProducts(filter: ProductQuery = {}) {
  return useQuery({
    queryKey: ['public-products', filter],
    queryFn: () => getProducts(filter),
  })
}

export function useProduct(slug: string | undefined) {
  return useQuery({
    queryKey: ['public-product', slug],
    queryFn: () => getProduct(slug ?? ''),
    enabled: Boolean(slug),
  })
}

export function usePageSections() {
  return useQuery({
    queryKey: ['public-page-sections'],
    queryFn: getPageSections,
  })
}
