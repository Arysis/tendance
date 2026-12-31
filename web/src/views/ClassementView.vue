<script setup>
import { computed, ref, watch } from 'vue'
import { api } from '../api.js'
import { categories } from '../libelles.js'
import LigneClassement from '../components/LigneClassement.vue'

const donnees = ref(null)
const erreur = ref('')
const categorie = ref('')
const groupe = ref(0)
const vue = ref('hausses') // sur téléphone, un classement à la fois

async function charger() {
  erreur.value = ''
  try {
    donnees.value = await api.get('/classement' + (categorie.value ? `?categorie=${categorie.value}` : ''))
    groupe.value = 0
  } catch (e) {
    erreur.value = e.message
  }
}
watch(categorie, charger, { immediate: true })

const populaires = computed(() => donnees.value?.populaires[groupe.value])
const vide = computed(() => donnees.value && !donnees.value.sujets && !categorie.value)
const resume = computed(() => {
  const { sujets: n, sans_suite: s } = donnees.value
  return `${n} ${n > 1 ? 'sujets suivis' : 'sujet suivi'}${s ? `, dont ${s} sans relevé depuis un mois` : ''}`
})
</script>

<template>
  <div class="pile">
    <div class="tete">
      <div class="pile-serree">
        <h1>Classement</h1>
        <p v-if="donnees && !vide" class="aide">{{ resume }}</p>
      </div>
      <select v-if="donnees && !vide" v-model="categorie" class="filtre" aria-label="Catégorie">
        <option value="">Toutes les catégories</option>
        <option v-for="(nom, code) in categories" :key="code" :value="code">{{ nom }}</option>
      </select>
    </div>

    <p v-if="erreur" class="erreur" role="alert">{{ erreur }}</p>

    <section v-if="vide" class="carte pile etroit">
      <h2>Aucun sujet suivi pour l'instant</h2>
      <p>Tendance compare le même chiffre d'une date à l'autre : il faut deux relevés pour voir une hausse.</p>
      <p>Connecte Claude pour qu'il envoie les chiffres de sa recherche, ou ajoute un premier relevé à la main.</p>
      <div class="boutons">
        <RouterLink class="bouton principal" to="/reglages">Connecter Claude</RouterLink>
        <RouterLink class="bouton secondaire" to="/tendance/ajouter">Ajouter un relevé</RouterLink>
      </div>
    </section>

    <template v-else-if="donnees">
      <div class="bascule telephone">
        <button :aria-pressed="vue === 'hausses'" @click="vue = 'hausses'">Hausses du mois</button>
        <button :aria-pressed="vue === 'populaires'" @click="vue = 'populaires'">Les plus populaires</button>
      </div>
      <div class="colonnes">
        <section class="carte" :class="{ cachee: vue !== 'hausses' }">
          <h2 class="ordinateur">Hausses du mois</h2>
          <p class="aide">Le dernier chiffre comparé au plus ancien des 31 jours précédents.</p>
          <ol v-if="donnees.hausses.length">
            <LigneClassement v-for="(l, i) in donnees.hausses" :key="l.sujet_id" :ligne="l" :rang="i + 1" mode="hausse" />
          </ol>
          <p v-else class="rien">Aucune hausse de 10 % ou plus. Un sujet apparaît ici dès que deux relevés à des dates différentes la montrent.</p>
          <template v-if="donnees.nouveaux.length">
            <h3>Nouveaux, depuis moins de 7 jours</h3>
            <ol><LigneClassement v-for="l in donnees.nouveaux" :key="l.sujet_id" :ligne="l" mode="nouveau" /></ol>
          </template>
        </section>
        <section class="carte" :class="{ cachee: vue !== 'populaires' }">
          <h2 class="ordinateur">Les plus populaires</h2>
          <template v-if="populaires">
            <label v-if="donnees.populaires.length > 1" class="mesure">
              <span class="aide">Chiffre comparé</span>
              <select v-model.number="groupe">
                <option v-for="(g, i) in donnees.populaires" :key="i" :value="i">{{ g.mesure }} ({{ g.lignes.length }})</option>
              </select>
            </label>
            <p v-else class="aide">Classés par {{ populaires.mesure }}.</p>
            <ol>
              <LigneClassement v-for="(l, i) in populaires.lignes" :key="l.sujet_id" :ligne="l" :rang="i + 1" mode="populaire" />
            </ol>
          </template>
          <p v-else class="rien">Aucun relevé depuis un mois.</p>
        </section>
      </div>
    </template>
  </div>
</template>

<style scoped>
.filtre { width: auto; max-width: 100%; }
.colonnes { display: grid; grid-template-columns: 1fr 1fr; gap: var(--e4); align-items: start; }
.colonnes > * { min-width: 0; }
ol { list-style: none; margin: var(--e2) 0 0; padding: 0; }
.rien { margin-top: var(--e3); color: var(--pierre); }
.mesure { margin-top: var(--e2); gap: var(--e1); }
h3 { margin-top: var(--e5); }
.telephone { display: none; }
@media (max-width: 860px) {
  .colonnes { grid-template-columns: 1fr; }
  .telephone { display: flex; }
  .ordinateur { display: none; }
  .cachee { display: none; }
}
@media (max-width: 640px) { .filtre { width: 100%; } }
</style>
