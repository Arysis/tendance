<script setup>
import { computed } from 'vue'

// Rend cliquables les adresses web et les e-mails d'un texte libre, sans jamais lire de HTML.
const props = defineProps({ texte: { type: String, required: true } })
const morceaux = computed(() =>
  props.texte.split(/(https?:\/\/[^\s)]+|[\w.+-]+@[\w-]+(?:\.[\w-]+)+)/).filter(Boolean).map((t) => ({
    t, lien: /^https?:\/\//.test(t) ? t : /^[\w.+-]+@[\w-]+(\.[\w-]+)+$/.test(t) ? `mailto:${t}` : null,
  })),
)
</script>

<template>
  <span><template v-for="(m, i) in morceaux" :key="i"><a v-if="m.lien" :href="m.lien" target="_blank" rel="noopener noreferrer">{{ m.t }}</a><template v-else>{{ m.t }}</template></template></span>
</template>
