<script setup>
import { computed } from 'vue'
import { numeroJour } from '../format.js'

// Courbe sans axes à côté d'un chiffre : elle donne la forme, le chiffre est écrit à droite.
const props = defineProps({ points: { type: Array, default: () => [] } })
const L = 72
const H = 28
const trace = computed(() => {
  if (props.points.length < 2) return null
  const xs = props.points.map((p) => numeroJour(p.jour))
  const ys = props.points.map((p) => p.valeur)
  const [x0, x1] = [xs[0], xs[xs.length - 1]]
  const max = Math.max(...ys) || 1 // depuis zéro : une petite baisse doit rester petite
  const pos = props.points.map((p, i) => [
    3 + ((xs[i] - x0) / (x1 - x0)) * (L - 8),
    H - 4 - (ys[i] / max) * (H - 8),
  ])
  return { d: 'M' + pos.map((p) => p.map((n) => n.toFixed(1)).join(' ')).join('L'), fin: pos[pos.length - 1] }
})
</script>

<template>
  <svg :width="L" :height="H" :viewBox="`0 0 ${L} ${H}`" aria-hidden="true">
    <template v-if="trace">
      <path :d="trace.d" fill="none" stroke="var(--sarcelle)" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />
      <circle :cx="trace.fin[0]" :cy="trace.fin[1]" r="3" fill="var(--sarcelle)" />
    </template>
  </svg>
</template>
