<script setup>
import { ref } from 'vue'
import { Check, Copy } from 'lucide-vue-next'

const props = defineProps({ texte: { type: String, required: true }, nom: { type: String, default: 'Copier' } })
const etat = ref('')

async function copier() {
  try {
    await navigator.clipboard.writeText(props.texte)
    etat.value = 'Copié'
  } catch {
    etat.value = 'Copie refusée'
  }
  setTimeout(() => { etat.value = '' }, 2500)
}
</script>

<template>
  <button type="button" class="bouton secondaire" @click="copier">
    <component :is="etat === 'Copié' ? Check : Copy" :size="18" :stroke-width="1.75" aria-hidden="true" /><span aria-live="polite">{{ etat || nom }}</span>
  </button>
</template>
