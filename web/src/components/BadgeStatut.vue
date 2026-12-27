<script setup>
import { computed } from 'vue'
import { Sparkles, RotateCcw, ArrowUpRight, ArrowRight, ArrowDownRight, Clock, Hourglass } from 'lucide-vue-next'
import { statuts } from '../libelles.js'

const props = defineProps({ statut: { type: String, required: true } })
const icones = { nouveau: Sparkles, repart: RotateCcw, hausse: ArrowUpRight, stable: ArrowRight, baisse: ArrowDownRight, a_suivre: Hourglass, ancien: Clock }
const infos = computed(() => statuts[props.statut])
</script>

<template>
  <span :class="['badge', statut]" :title="infos.aide">
    <component :is="icones[statut]" :size="14" :stroke-width="2" aria-hidden="true" />{{ infos.nom }}
  </span>
</template>

<style scoped>
.badge {
  display: inline-flex; align-items: center; gap: var(--e1); padding: 1px var(--e2); white-space: nowrap;
  border-radius: 4px 4px 4px 0; font-size: 13px; font-weight: 500; background: var(--lin-clair); color: var(--pierre);
}
.repart, .hausse { background: var(--safran-clair); color: var(--safran-fonce); }
.nouveau { background: var(--bleu-clair); color: var(--bleu-fonce); }
</style>
