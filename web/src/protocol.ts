export interface Hit {
  name: string
  distance: number
}

export interface PriceSource {
  publisher: string
  source_url: string
  download_date: string
}

export interface PharmacistMedicine {
  name: string
  drug_code: string
  form: string
  release: string
  ingredients: { name: string; strength: number; unit: string }[]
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
  ceiling?: { ceiling_price_paise: number; unit: string; source_date: string }
  pharmacist?: PharmacistMedicine
}

export interface PrescriptionItem {
  brand: string
  tablets_per_day: string
}

export interface PeriodCost {
  brand_paise: number
  generic_paise: number
  savings_paise: number
}

export interface PrescriptionEstimate {
  rows: {
    brand: string
    matched: boolean
    costs?: { unit: PeriodCost; monthly: PeriodCost; yearly: PeriodCost }
    status: string
    pharmacist?: PharmacistMedicine
    ingredients?: string[]
    tablets_in_pack?: number
  }[]
  exact_matches: number
  estimated_rows: number
  monthly: PeriodCost
  yearly: PeriodCost
  sources: Record<'brands' | 'janaushadhi', PriceSource>
}

export type Request =
  | { type: 'load'; base: string }
  | { type: 'search'; id: number; query: string }
  | { type: 'scan-search'; id: number; queries: string[] }
  | { type: 'match'; id: number; brand: string }
  | { type: 'prescription'; id: number; items: PrescriptionItem[] }
  | { type: 'family'; id: number; items: PrescriptionItem[] }

export type Reply =
  | { type: 'ready' }
  | { type: 'search'; id: number; hits: Hit[] }
  | { type: 'scan-search'; id: number; hits: Hit[] }
  | { type: 'match'; id: number; result: MatchResult }
  | { type: 'prescription'; id: number; estimate: PrescriptionEstimate }
  | { type: 'family'; id: number; estimate: PrescriptionEstimate }
  | { type: 'error'; id?: number; scope?: 'prescription' | 'family' | 'scan-search'; message: string }
