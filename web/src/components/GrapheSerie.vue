<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { jourCourt, jourLong, nombre, nombreComplet, numeroJour } from '../format.js'

// Courbe d'une seule série. L'échelle part de zéro : une petite hausse ne doit pas paraître énorme.
const props = defineProps({ points: { type: Array, required: true }, unite: { type: String, required: true } })
const boite = ref(null)
const largeur = ref(600)
const H = 220
const marge = { h: 14, d: 16, b: 28, g: 52 }
let observateur
onMounted(() => {
  observateur = new ResizeObserver(([e]) => { largeur.value = Math.max(240, e.contentRect.width) })
  observateur.observe(boite.value)
})
onBeforeUnmount(() => observateur.disconnect())

// Des graduations rondes : 1, 2 ou 5 fois une puissance de 10.
const echelle = computed(() => {
  const max = Math.max(...props.points.map((p) => p.valeur)) || 1
  const brut = max / 4
  const puissance = 10 ** Math.floor(Math.log10(brut))
  const pas = [1, 2, 5, 10].map((n) => n * puissance).find((n) => n >= brut)
  const haut = Math.ceil(max / pas - 1e-9) * pas
  return { haut, graduations: Array.from({ length: Math.round(haut / pas) + 1 }, (_, i) => i * pas) }
})
const y = (v) => H - marge.b - (v / echelle.value.haut) * (H - marge.h - marge.b)
const places = computed(() => {
  const js = props.points.map((p) => numeroJour(p.jour))
  const etendue = js[js.length - 1] - js[0]
  const utile = largeur.value - marge.g - marge.d
  return props.points.map((p, i) => ({ ...p, x: marge.g + (etendue ? ((js[i] - js[0]) / etendue) * utile : utile / 2), y: y(p.valeur) }))
})
const trace = computed(() => 'M' + places.value.map((p) => `${p.x.toFixed(1)} ${p.y.toFixed(1)}`).join('L'))
const aire = computed(() => {
  const l = places.value
  return `${trace.value}L${l[l.length - 1].x.toFixed(1)} ${y(0)}L${l[0].x.toFixed(1)} ${y(0)}Z`
})
// Dates écrites : première, dernière, et celles du milieu qui ont la place.
const dates = computed(() => {
  const l = places.value
  const res = [l[0]]
  const fin = l[l.length - 1]
  for (const p of l.slice(1, -1)) if (p.x - res[res.length - 1].x > 72 && fin.x - p.x > 72) res.push(p)
  if (l.length > 1) res.push(fin)
  return res
})

const vise = ref(null)
const cible = computed(() => (vise.value == null ? null : places.value[vise.value]))
function viser(e) {
  const x = e.clientX - boite.value.getBoundingClientRect().left
  let mieux = 0
  places.value.forEach((p, i) => { if (Math.abs(p.x - x) < Math.abs(places.value[mieux].x - x)) mieux = i })
  vise.value = mieux
}
function clavier(e) {
  const pas = { ArrowLeft: -1, ArrowRight: 1 }[e.key]
  if (!pas) return
  e.preventDefault()
  const n = places.value.length
  vise.value = Math.min(n - 1, Math.max(0, (vise.value ?? n - 1 - pas) + pas))
}
</script>

<template>
  <div
    ref="boite" class="graphe" tabindex="0" role="img"
    :aria-label="`Courbe, ${unite}. ${points.length} points. Le détail est dans le tableau des relevés.`"
    @pointermove="viser" @pointerdown="viser" @pointerleave="vise = null" @blur="vise = null" @keydown="clavier"
  >
    <svg :width="largeur" :height="H" aria-hidden="true">
      <g v-for="g in echelle.graduations" :key="g">
        <line :x1="marge.g" :x2="largeur - marge.d" :y1="y(g)" :y2="y(g)" stroke="var(--lin)" />
        <text :x="marge.g - 8" :y="y(g) + 4" text-anchor="end">{{ nombre(g) }}</text>
      </g>
      <text
        v-for="(d, i) in dates" :key="d.jour" :x="d.x" :y="H - 8"
        :text-anchor="dates.length > 1 && i === dates.length - 1 ? 'end' : i === 0 && dates.length > 1 ? 'start' : 'middle'"
      >{{ jourCourt(d.jour) }}</text>
      <template v-if="places.length > 1">
        <path :d="aire" fill="var(--sarcelle)" fill-opacity="0.1" />
        <path :d="trace" fill="none" stroke="var(--sarcelle)" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" />
      </template>
      <line v-if="cible" :x1="cible.x" :x2="cible.x" :y1="marge.h" :y2="H - marge.b" stroke="var(--pierre)" />
      <circle v-for="(p, i) in places" :key="p.jour" :cx="p.x" :cy="p.y" :r="vise === i ? 6 : 4" fill="var(--sarcelle)" stroke="var(--blanc)" stroke-width="2" />
    </svg>
    <div v-if="cible" class="bulle" :style="cible.x > largeur / 2 ? { right: `${largeur - cible.x + 12}px` } : { left: `${cible.x + 12}px` }">
      <strong>{{ nombreComplet(cible.valeur) }}</strong>
      <span>{{ unite }}</span>
      <span>{{ jourLong(cible.jour) }}</span>
    </div>
  </div>
</template>

<style scoped>
.graphe { position: relative; touch-action: pan-y; }
svg { display: block; max-width: 100%; }
text { font: 400 12px var(--police-texte); fill: var(--pierre); font-variant-numeric: tabular-nums; }
.bulle {
  position: absolute; top: var(--e2); display: grid; padding: var(--e2) var(--e3); pointer-events: none; max-width: 180px;
  background: var(--blanc); border: 1px solid var(--lin); border-radius: var(--rayon); box-shadow: var(--ombre);
  font-size: 13px; line-height: 1.4; color: var(--pierre);
}
.bulle strong { font-size: 16px; color: var(--encre); }
</style>
