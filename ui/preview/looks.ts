import { appLook, type MapLook } from '../src/mapStyle.ts'

// Each variant's look, by its #name. A variant's own unknown cover goes in preview.css.
export const looks: Record<string, MapLook> = {
  'variant-a': appLook,
}
