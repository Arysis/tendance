<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../api.js'
import { categories } from '../libelles.js'
import { aujourdhui, versNombre } from '../format.js'

const route = useRoute()
const q = (c) => (typeof route.query[c] === 'string' ? route.query[c] : '')
const form = reactive({ sujet: q('sujet'), categorie: 'autre', source: q('source'), mesure: q('mesure'), nature: 'periode', valeur: '', jour: aujourdhui(), lien: '' })
const sujets = ref([])
const erreur = ref('')
const ajoute = ref(null)
const envoi = ref(false)

const charger = async () => { sujets.value = await api.get('/sujets') }
onMounted(() => charger().catch((e) => { erreur.value = e.message }))

const simple = (s) => s.toLowerCase().normalize('NFD').replace(/\p{Mn}/gu, '').replace(/\s+/g, ' ').trim()
const connu = computed(() => sujets.value.find((s) => simple(s.nom) === simple(form.sujet)))
// La nature d'une série déjà suivie ne change plus : on la reprend.
const serie = computed(() => connu.value?.series.find((s) => simple(s.source) === simple(form.source) && simple(s.mesure) === simple(form.mesure)))
const toutes = computed(() => (connu.value?.series.length ? connu.value.series : sujets.value.flatMap((s) => s.series)))
const uniques = (c) => [...new Set(toutes.value.map((s) => s[c]))].sort((a, b) => a.localeCompare(b, 'fr'))

async function ajouter() {
  erreur.value = ''
  ajoute.value = null
  const valeur = versNombre(form.valeur)
  if (!Number.isFinite(valeur) || valeur < 0) {
    erreur.value = 'Le chiffre doit être un nombre positif, par exemple 12 500.'
    return
  }
  envoi.value = true
  try {
    const corps = { ...form, valeur, nature: serie.value?.nature || form.nature }
    if (connu.value) delete corps.categorie
    ajoute.value = await api.post('/releves', corps)
    form.valeur = ''
    form.lien = ''
    await charger()
  } catch (e) {
    erreur.value = e.message
  } finally {
    envoi.value = false
  }
}
</script>

<template>
  <div class="pile etroit">
    <div class="pile-serree">
      <h1>Ajouter un relevé</h1>
      <p class="aide">Un relevé est un chiffre lu à une date. Pour voir une hausse, relève le même chiffre à la même source plus tard.</p>
    </div>
    <form class="carte" @submit.prevent="ajouter">
      <label>Sujet
        <input v-model="form.sujet" list="noms" maxlength="120" autocomplete="off" required placeholder="Jeux incrémentaux" />
      </label>
      <label v-if="!connu">Catégorie du nouveau sujet
        <select v-model="form.categorie"><option v-for="(nom, code) in categories" :key="code" :value="code">{{ nom }}</option></select>
      </label>
      <div class="ligne-champs">
        <label>Source <input v-model="form.source" list="sources" maxlength="60" autocomplete="off" required placeholder="Steam" /></label>
        <label>Ce que compte le chiffre <input v-model="form.mesure" list="mesures" maxlength="60" autocomplete="off" required placeholder="joueurs en même temps" /></label>
      </div>
      <label v-if="!serie">Type de chiffre
        <select v-model="form.nature">
          <option value="periode">Un niveau : joueurs en même temps, vues par semaine</option>
          <option value="cumul">Un total depuis le début : vues totales</option>
        </select>
      </label>
      <div class="ligne-champs">
        <label>Chiffre <input v-model="form.valeur" inputmode="decimal" autocomplete="off" required placeholder="12 500" /></label>
        <label>Date <input v-model="form.jour" type="date" :max="aujourdhui()" required /></label>
      </div>
      <label>Lien vers la source, facultatif <input v-model="form.lien" type="url" autocomplete="off" placeholder="https://" /></label>
      <p v-if="erreur" class="erreur" role="alert">{{ erreur }}</p>
      <p v-if="ajoute" class="succes" role="status">Relevé enregistré. <RouterLink :to="`/tendance/sujets/${ajoute.id}`">Voir {{ ajoute.nom }}</RouterLink></p>
      <button class="bouton principal" :disabled="envoi">Enregistrer le relevé</button>
    </form>
    <datalist id="noms"><option v-for="s in sujets" :key="s.id" :value="s.nom" /></datalist>
    <datalist id="sources"><option v-for="v in uniques('source')" :key="v" :value="v" /></datalist>
    <datalist id="mesures"><option v-for="v in uniques('mesure')" :key="v" :value="v" /></datalist>
  </div>
</template>
