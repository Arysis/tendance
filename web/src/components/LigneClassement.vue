<script setup>
import { computed } from 'vue'
import { jourCourt, nombre, variation } from '../format.js'
import BadgeStatut from './BadgeStatut.vue'
import MiniCourbe from './MiniCourbe.vue'

// Une place du classement. mode « hausse » : la variation en grand ;
// « populaire » et « nouveau » : le chiffre en grand.
const props = defineProps({ ligne: { type: Object, required: true }, rang: { type: Number, default: null }, mode: { type: String, required: true } })
const b = computed(() => props.ligne.bilan)
const cumul = computed(() => props.ligne.nature === 'cumul')
const texteVariation = computed(() => {
  if (b.value.variation_pct != null) return variation(b.value.variation_pct)
  return b.value.actuel > 0 ? 'parti de 0' : ''
})
// Pour un total, la hausse porte sur le gain par jour : on montre ce qui est vraiment comparé.
const comparaison = computed(() =>
  b.value.actuel == null
    ? ''
    : `${nombre(b.value.avant)} → ${nombre(b.value.actuel)}${cumul.value ? ' par jour' : ''}, depuis le ${jourCourt(b.value.jour_avant)}`,
)
</script>

<template>
  <li>
    <RouterLink :to="`/sujets/${ligne.sujet_id}`" class="rangee">
      <span class="rang">{{ rang }}</span>
      <span class="textes">
        <strong>{{ ligne.nom }}</strong>
        <small>{{ ligne.source }}<template v-if="mode !== 'populaire'">, {{ ligne.mesure }}</template></small>
        <small v-if="mode === 'hausse'">{{ comparaison }}</small>
        <span class="statut"><BadgeStatut :statut="b.statut" /></span>
      </span>
      <MiniCourbe class="courbe" :points="ligne.points" />
      <span class="chiffres">
        <strong>{{ mode === 'hausse' ? texteVariation : nombre(b.valeur) }}</strong>
        <small v-if="mode === 'populaire' && texteVariation">{{ cumul ? 'gain/jour ' : '' }}{{ texteVariation }}</small>
      </span>
    </RouterLink>
  </li>
</template>

<style scoped>
li { border-top: 1px solid var(--lin); }
li:first-child { border-top: 0; }
.rangee {
  display: grid; grid-template-columns: 22px minmax(0, 1fr) auto minmax(64px, auto); gap: var(--e3); align-items: center;
  padding: var(--e3) 0; color: var(--encre); text-decoration: none;
}
.rangee:hover strong { color: var(--sarcelle); }
.rang { color: var(--pierre); font-variant-numeric: tabular-nums; font-weight: 600; }
.textes { display: grid; gap: 1px; justify-items: start; min-width: 0; }
.textes strong { font-weight: 600; line-height: 1.35; }
small { color: var(--pierre); font-size: 13px; line-height: 1.4; }
.statut { margin-top: var(--e1); }
.chiffres { text-align: right; display: grid; }
.chiffres strong { font-size: 18px; font-variant-numeric: tabular-nums; white-space: nowrap; }
@media (max-width: 400px) { .courbe { width: 48px; } .rangee { gap: var(--e2); } }
</style>
