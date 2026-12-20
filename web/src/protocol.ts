export interface Hit {
  name: string
  distance: number
}

export interface PriceSource {
  publisher: string
  source_url: string
  download_date: string
}

export interface MatchResult {
  matched: boolean
  brand: string
  composition?: string
  generic?: string
  drug_code?: string
  brand_pack?: string
  generic_pack?: string
  brand_price_paise?: number
  generic_price_paise?: number
  savings_per_brand_pack_paise?: number
  brand_price_source?: PriceSource
  generic_price_source?: PriceSource
  reason: string
}

export type Request =
  | { type: 'load'; base: string }
  | { type: 'search'; id: number; query: string }
  | { type: 'match'; id: number; brand: string }

export type Reply =
  | { type: 'ready' }
  | { type: 'search'; id: number; hits: Hit[] }
  | { type: 'match'; id: number; result: MatchResult }
  | { type: 'error'; id?: number; message: string }
