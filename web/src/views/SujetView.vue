<script setup>
import { computed, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ExternalLink } from 'lucide-vue-next'
import { api } from '../api.js'
import { demanderConfirmation } from '../confirmation.js'
import { categories } from '../libelles.js'
import { aujourdhui, jourCourt, jourLong, nombre, nombreComplet, numeroJour, variation } from '../format.js'
import BadgeStatut from '../components/BadgeStatut.vue'
import GrapheSerie from '../components/GrapheSerie.vue'

const props = defineProps({ id: { type: String, required: true } })
const router = useRouter()
const sujet = ref(null)
const erreur = ref('')
const periode = ref(31)
const periodes = [[31, '1 mois'], [92, '3 mois'], [0, 'Tout']]
const edition = ref(false)
const form = reactive({ nom: '', categorie: '', description: '', debut: '', notes: '' })
const envoi = ref(false)
const erreurForm = ref('')

async function charger() {
  sujet.value = null
  erreur.value = ''
  edition.value = false
  try {
    sujet.value = await api.get(`/sujets/${props.id}`)
  } catch (e) {
    erreur.value = e.status === 404 ? "Ce sujet n'existe plus." : e.message
  }
}
watch(() => props.id, charger, { immediate: true })

const series = computed(() =>
  sujet.value.series.map((s) => {
    const cumul = s.nature === 'cumul'
    const points = (cumul ? s.rythme || [] : s.releves).filter(
      (p) => !periode.value || numeroJour(s.bilan.jour) - numeroJour(p.jour) <= periode.value,
    )
    return { ...s, cumul, points, unite: cumul ? `${s.mesure}, gain par jour` : s.mesure, recents: [...s.releves].reverse() }
  }),
)
const avant = (s) => `${nombreComplet(s.bilan.avant)} → ${nombreComplet(s.bilan.actuel)}${s.cumul ? ' par jour' : ''}, depuis le ${jourLong(s.bilan.jour_avant)}`

function ouvrirEdition() {
  for (const c of Object.keys(form)) form[c] = sujet.value[c]
  erreurForm.value = ''
  edition.value = true
}

async function enregistrer() {
  envoi.value = true
  erreurForm.value = ''
  try {
    sujet.value = await api.put(`/sujets/${props.id}`, { ...form })
    edition.value = false
  } catch (e) {
    if (e.sujetId) await proposerFusion(e.sujetId)
    else erreurForm.value = e.message
  } finally {
    envoi.value = false
  }
}

async function proposerFusion(vers) {
  const ok = await demanderConfirmation({
    titre: `« ${form.nom} » existe déjà`,
    message: 'Fusionner les deux ? Les relevés et les notes de ce sujet rejoignent l\'autre, puis celui-ci disparaît.',
    action: 'Fusionner',
  })
  if (!ok) return
  try {
    await api.post(`/sujets/${props.id}/fusionner`, { vers })
    router.replace(`/tendance/sujets/${vers}`)
  } catch (e) {
    erreurForm.value = e.message
  }
}

async function agir(f) {
  erreur.value = ''
  try {
    await f()
  } catch (e) {
    erreur.value = e.message
  }
}
const archiver = () => agir(async () => { sujet.value = await api.put(`/sujets/${props.id}`, { archive: !sujet.value.archive }) })

async function supprimer() {
  const ok = await demanderConfirmation({
    titre: `Supprimer « ${sujet.value.nom} » ?`,
    message: 'Tous ses relevés sont effacés. Pour garder l\'historique, archive-le plutôt.',
    action: 'Supprimer',
  })
  if (ok) await agir(async () => { await api.del(`/sujets/${props.id}`); router.replace('/tendance/sujets') })
}

async function supprimerReleve(s, r) {
  const ok = await demanderConfirmation({
    titre: 'Supprimer ce relevé ?', message: `${nombreComplet(r.valeur)}, ${s.mesure}, le ${jourLong(r.jour)}.`, action: 'Supprimer',
  })
  if (ok) await agir(async () => { await api.del(`/releves/${r.id}`); sujet.value = await api.get(`/sujets/${props.id}`) })
}
</script>

<template>
  <div class="pile">
    <p v-if="erreur" class="erreur" role="alert">{{ erreur }} <RouterLink to="/tendance/sujets">Retour aux sujets</RouterLink></p>
    <template v-if="sujet">
      <div class="tete">
        <div class="pile-serree titre">
          <h1>{{ sujet.nom }}</h1>
          <p class="aide">
            {{ categories[sujet.categorie] }}<template v-if="sujet.debut">, on en parle depuis le {{ jourLong(sujet.debut) }}</template><template v-if="sujet.archive">, archivé</template>
          </p>
          <p v-if="sujet.description">{{ sujet.description }}</p>
        </div>
        <div v-if="!edition" class="boutons">
          <button class="bouton secondaire" @click="ouvrirEdition">Modifier</button>
          <button class="bouton secondaire" @click="archiver">{{ sujet.archive ? 'Suivre de nouveau' : 'Archiver' }}</button>
        </div>
      </div>

      <form v-if="edition" class="carte" @submit.prevent="enregistrer">
        <label>Nom <input v-model="form.nom" maxlength="120" required /></label>
        <div class="ligne-champs">
          <label>Catégorie
            <select v-model="form.categorie"><option v-for="(nom, code) in categories" :key="code" :value="code">{{ nom }}</option></select>
          </label>
          <label>On en parle depuis <input v-model="form.debut" type="date" :max="aujourdhui()" /></label>
        </div>
        <label>Description <input v-model="form.description" maxlength="500" /></label>
        <label>Notes <textarea v-model="form.notes" rows="4" maxlength="5000"></textarea></label>
        <p v-if="erreurForm" class="erreur" role="alert">{{ erreurForm }}</p>
        <div class="boutons">
          <button class="bouton principal" :disabled="envoi">Enregistrer</button>
          <button type="button" class="bouton secondaire" @click="edition = false">Annuler</button>
          <button type="button" class="bouton secondaire danger" @click="supprimer">Supprimer le sujet</button>
        </div>
      </form>
      <section v-else-if="sujet.notes" class="carte pile-serree"><h2>Notes</h2><p class="notes">{{ sujet.notes }}</p></section>

      <div v-if="series.length" class="bascule periode" role="group" aria-label="Période des courbes">
        <button v-for="[j, nom] in periodes" :key="j" :aria-pressed="periode === j" @click="periode = j">{{ nom }}</button>
      </div>

      <section v-for="s in series" :key="s.id" class="carte pile">
        <div class="tete">
          <div class="pile-serree">
            <h2>{{ s.source }}, {{ s.mesure }}</h2>
            <BadgeStatut class="badge-serie" :statut="s.bilan.statut" />
          </div>
          <div class="resume">
            <strong>{{ nombre(s.bilan.valeur) }}</strong>
            <span v-if="s.bilan.variation_pct != null">{{ s.cumul ? 'gain/jour ' : '' }}{{ variation(s.bilan.variation_pct) }}</span>
          </div>
        </div>
        <p v-if="s.bilan.actuel != null" class="aide">{{ avant(s) }}</p>
        <p v-if="s.cumul" class="aide">Un total monte toujours. La courbe et la hausse portent donc sur le gain par jour.</p>
        <GrapheSerie v-if="s.points.length > 1" :points="s.points" :unite="s.unite" />
        <p v-else class="aide">La courbe apparaît à partir de {{ s.cumul ? 'trois relevés' : 'deux relevés' }} sur la période choisie.</p>
        <details>
          <summary>Relevés ({{ s.releves.length }})</summary>
          <table>
            <thead><tr><th>Date</th><th class="num">Chiffre</th><th><span class="cache">Actions</span></th></tr></thead>
            <tbody>
              <tr v-for="r in s.recents" :key="r.id">
                <td>{{ jourLong(r.jour) }}</td>
                <td class="num">{{ nombreComplet(r.valeur) }}</td>
                <td class="actions">
                  <a v-if="r.lien" class="lien-bouton" :href="r.lien" target="_blank" rel="noopener noreferrer">Source <ExternalLink :size="14" aria-hidden="true" /></a>
                  <button class="lien-bouton danger" :aria-label="`Supprimer le relevé du ${jourCourt(r.jour)}`" @click="supprimerReleve(s, r)">Supprimer</button>
                </td>
              </tr>
            </tbody>
          </table>
        </details>
        <RouterLink class="bouton secondaire ajout" :to="{ path: '/tendance/ajouter', query: { sujet: sujet.nom, source: s.source, mesure: s.mesure } }">Ajouter un relevé</RouterLink>
      </section>
      <section v-if="!series.length" class="carte pile">
        <p>Ce sujet n'a plus de relevé.</p>
        <RouterLink class="bouton secondaire ajout" :to="{ path: '/tendance/ajouter', query: { sujet: sujet.nom } }">Ajouter un relevé</RouterLink>
      </section>
    </template>
  </div>
</template>

<style scoped>
.titre { flex: 1 1 300px; min-width: 0; }
.notes { white-space: pre-wrap; }
.periode { justify-self: start; }
.badge-serie { justify-self: start; }
.resume { display: grid; justify-items: end; }
.resume strong { font-size: 32px; line-height: 1.1; font-weight: 600; }
.resume span { font-weight: 600; }
.ajout { justify-self: start; }
summary { cursor: pointer; font-weight: 500; min-height: 44px; display: flex; align-items: center; color: var(--sarcelle); }
summary::before { content: '+'; width: 18px; }
details[open] summary::before { content: '−'; }
table { width: 100%; border-collapse: collapse; }
th { text-align: left; font-weight: 500; font-size: 13px; color: var(--pierre); }
td { border-top: 1px solid var(--lin); padding: 2px var(--e2) 2px 0; font-size: 15px; }
.num { text-align: right; font-variant-numeric: tabular-nums; padding-right: var(--e4); }
.actions { text-align: right; padding-right: 0; }
.actions .lien-bouton + .lien-bouton { margin-left: var(--e4); }
.cache { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; white-space: nowrap; }
@media (max-width: 640px) {
  .resume { justify-items: start; }
  .actions .lien-bouton { display: flex; justify-content: flex-end; margin-left: auto !important; min-height: 36px; }
}
</style>
