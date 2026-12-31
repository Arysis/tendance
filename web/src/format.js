const entier = new Intl.NumberFormat('fr-FR', { maximumFractionDigits: 1 })
const court = new Intl.NumberFormat('fr-FR', { notation: 'compact', maximumFractionDigits: 1 })

// En entier jusqu'à 10 000, abrégé ensuite : 1 284, 12,9 k, 4,2 M.
export const nombre = (v) => (v < 10000 ? nombreComplet(v) : court.format(v))
export const nombreComplet = (v) => entier.format(v >= 1000 ? Math.round(v) : v)

// +50 %, -12 %, x 12 au-delà de 1 000 %.
export function variation(v) {
  if (v >= 1000) return `x ${entier.format(Math.round(v / 10) / 10 + 1)}`
  const n = Math.abs(v) < 10 ? Math.round(v * 10) / 10 : Math.round(v)
  return `${n > 0 ? '+' : ''}${entier.format(n)} %`
}

const versDate = (iso) => new Date(`${iso}T00:00:00`)
export const jourCourt = (iso) => versDate(iso).toLocaleDateString('fr-FR', { day: 'numeric', month: 'short' })
export const jourLong = (iso) => versDate(iso).toLocaleDateString('fr-FR', { day: 'numeric', month: 'long', year: 'numeric' })
export const numeroJour = (iso) => Math.round(Date.parse(`${iso}T00:00:00Z`) / 86400000)

export const aujourdhui = () => {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

// "12 500" ou "12,5" → nombre ; NaN si la saisie est invalide.
export const versNombre = (saisie) => {
  const t = String(saisie).replace(/\s/g, '').replace(',', '.')
  return t === '' ? NaN : Number(t)
}

export const jourSemaine = (iso) => {
  const t = versDate(iso).toLocaleDateString('fr-FR', { weekday: 'long', day: 'numeric', month: 'long' })
  return t.charAt(0).toUpperCase() + t.slice(1)
}
export const simple = (s) => s.toLowerCase().normalize('NFD').replace(/\p{Mn}/gu, '')
