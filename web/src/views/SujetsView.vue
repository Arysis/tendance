<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../api.js'
import { categories } from '../libelles.js'
import { jourCourt, nombre } from '../format.js'
import BadgeStatut from '../components/BadgeStatut.vue'

const sujets = ref(null)
const erreur = ref('')
const cherche = ref('')
const archives = ref(false)

onMounted(async () => {
  try {
    sujets.value = await api.get('/sujets')
  } catch (e) {
    erreur.value = e.message
  }
})

const simple = (s) => s.toLowerCase().normalize('NFD').replace(/\p{Mn}/gu, '')
const visibles = computed(() =>
  (sujets.value || []).filter((s) => s.archive === archives.value && simple(`${s.nom} ${categories[s.categorie]}`).includes(simple(cherche.value.trim()))),
)
const nbArchives = computed(() => (sujets.value || []).filter((s) => s.archive).length)
// La série relevée le plus récemment résume le sujet.
const derniere = (s) => s.series.reduce((a, b) => (!a || b.bilan.jour > a.bilan.jour ? b : a), null)
</script>

<template>
  <div class="pile">
    <div class="tete">
      <h1>Sujets</h1>
      <RouterLink class="bouton principal" to="/tendance/ajouter">Ajouter un relevé</RouterLink>
    </div>
    <p v-if="erreur" class="erreur" role="alert">{{ erreur }}</p>
    <template v-if="sujets">
      <input v-model="cherche" type="search" placeholder="Chercher un sujet ou une catégorie" aria-label="Chercher un sujet ou une catégorie" />
      <div v-if="nbArchives" class="bascule">
        <button :aria-pressed="!archives" @click="archives = false">Suivis ({{ sujets.length - nbArchives }})</button>
        <button :aria-pressed="archives" @click="archives = true">Archivés ({{ nbArchives }})</button>
      </div>
      <ul v-if="visibles.length" class="carte">
        <li v-for="s in visibles" :key="s.id">
          <RouterLink :to="`/tendance/sujets/${s.id}`">
            <span class="textes">
              <strong>{{ s.nom }}</strong>
              <small>{{ categories[s.categorie] }}<template v-if="derniere(s)">, relevé le {{ jourCourt(derniere(s).bilan.jour) }}</template></small>
            </span>
            <span v-if="derniere(s)" class="droite">
              <span class="valeur">{{ nombre(derniere(s).bilan.valeur) }} <small>{{ derniere(s).mesure }}</small></span>
              <BadgeStatut :statut="derniere(s).bilan.statut" />
            </span>
            <small v-else>Aucun relevé</small>
          </RouterLink>
        </li>
      </ul>
      <p v-else class="aide">{{ cherche ? 'Aucun sujet ne correspond.' : 'Aucun sujet ici.' }}</p>
    </template>
  </div>
</template>

<style scoped>
ul { list-style: none; margin: 0; padding-top: 0; padding-bottom: 0; }
li + li { border-top: 1px solid var(--lin); }
li a { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, auto); gap: var(--e3); align-items: center; padding: var(--e3) 0; color: var(--encre); text-decoration: none; }
li a:hover strong { color: var(--sarcelle); }
.textes { display: grid; }
strong { font-weight: 600; line-height: 1.35; }
small { color: var(--pierre); font-size: 13px; font-weight: 400; }
.droite { display: grid; justify-items: end; gap: var(--e1); text-align: right; }
.valeur { font-weight: 600; }
@media (max-width: 640px) { .valeur small { display: block; } }
</style>
