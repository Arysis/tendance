<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../api.js'
import { JOURS_RELANCE, groupesPiste, statutsPiste, typesPiste } from '../libelles.js'
import { aujourdhui, jourCourt, nombre, numeroJour, simple } from '../format.js'

const pistes = ref(null)
const erreur = ref('')
const cherche = ref('')
const groupe = ref(0)

onMounted(async () => {
  try {
    pistes.value = await api.get('/pistes')
    // S'il n'y a rien à contacter, ouvrir le premier groupe qui a quelque chose.
    groupe.value = Math.max(0, groupes.value.findIndex((g) => g.pistes.length))
  } catch (e) {
    erreur.value = e.message
  }
})

const aRelancer = (p) => p.statut === 'contactee' && numeroJour(aujourdhui()) - numeroJour(p.statut_le) >= JOURS_RELANCE
// Les relances d'abord, puis les meilleures notes.
const trier = (l) => [...l].sort((a, b) => aRelancer(b) - aRelancer(a) || (b.note ?? -1) - (a.note ?? -1) || b.trouvee_le.localeCompare(a.trouvee_le))
const groupes = computed(() => groupesPiste.map((g) => ({ ...g, pistes: trier((pistes.value || []).filter((p) => g.statuts.includes(p.statut))) })))
// Une recherche regarde dans toute la liste, quel que soit le groupe ouvert.
const visibles = computed(() => {
  const mot = simple(cherche.value.trim())
  if (!mot) return groupes.value[groupe.value].pistes
  return trier(pistes.value.filter((p) => simple(`${p.nom} ${p.ville} ${p.raison} ${typesPiste[p.type]}`).includes(mot)))
})
const dernier = computed(() => {
  const jour = pistes.value?.reduce((m, p) => (p.trouvee_le > m ? p.trouvee_le : m), '')
  return jour && { jour, n: pistes.value.filter((p) => p.trouvee_le === jour).length }
})

async function changerStatut(p, statut) {
  erreur.value = ''
  const avant = p.statut
  p.statut = statut
  try {
    Object.assign(p, await api.put(`/pistes/${p.id}`, { statut }))
  } catch (e) {
    p.statut = avant
    erreur.value = e.message
  }
}
</script>

<template>
  <div class="pile">
    <div class="pile-serree">
      <h1>Agences et missions</h1>
      <p v-if="dernier" class="aide">Dernier ajout le {{ jourCourt(dernier.jour) }} : {{ dernier.n }} {{ dernier.n > 1 ? 'pistes' : 'piste' }}. Claude cherche le lundi, le mercredi et le vendredi.</p>
    </div>
    <p v-if="erreur" class="erreur" role="alert">{{ erreur }}</p>

    <section v-if="pistes && !pistes.length" class="carte pile etroit">
      <h2>Aucune piste pour l'instant</h2>
      <p>Claude ajoute ici les agences et les missions qu'il trouve le lundi, le mercredi et le vendredi.</p>
      <div class="boutons"><RouterLink class="bouton secondaire" to="/postuler/ajouter">Ajouter une piste</RouterLink></div>
    </section>

    <template v-else-if="pistes">
      <div class="bascule groupes" role="group" aria-label="Statut">
        <button v-for="(g, i) in groupes" :key="g.nom" :aria-pressed="!cherche.trim() && groupe === i" @click="groupe = i; cherche = ''">{{ g.nom }} ({{ g.pistes.length }})</button>
      </div>
      <input v-model="cherche" type="search" placeholder="Chercher dans toute la liste" aria-label="Chercher dans toute la liste" />

      <table v-if="visibles.length" class="carte">
        <thead><tr><th>Note</th><th>Nom</th><th>Pour et contre</th><th>Trouvée</th><th>Statut</th></tr></thead>
        <tbody>
          <tr v-for="p in visibles" :key="p.id">
            <td class="note"><strong v-if="p.note != null">{{ nombre(p.note) }}</strong><small v-if="p.note != null">/10</small><small v-else>Sans note</small></td>
            <td class="nom">
              <RouterLink :to="`/postuler/${p.id}`">{{ p.nom }}</RouterLink>
              <small>{{ typesPiste[p.type] }}<template v-if="p.ville">, {{ p.ville }}</template></small>
              <small v-if="p.message" class="pret">Message prêt</small>
            </td>
            <td class="raison">{{ p.raison }}</td>
            <td class="date">{{ jourCourt(p.trouvee_le) }}</td>
            <td class="statut">
              <select :value="p.statut" :aria-label="`Statut de ${p.nom}`" @change="changerStatut(p, $event.target.value)">
                <option v-for="(nom, code) in statutsPiste" :key="code" :value="code">{{ nom }}</option>
              </select>
              <small v-if="aRelancer(p)" class="relance">À relancer, contactée le {{ jourCourt(p.statut_le) }}</small>
              <small v-else-if="p.statut_le !== p.trouvee_le">Depuis le {{ jourCourt(p.statut_le) }}</small>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-else class="aide">{{ cherche ? 'Aucune piste ne correspond.' : 'Aucune piste ici.' }}</p>
    </template>
  </div>
</template>

<style scoped>
table { border-collapse: separate; border-spacing: 0; width: 100%; padding-top: 0; padding-bottom: 0; }
th { text-align: left; font-weight: 500; font-size: 13px; color: var(--pierre); padding: var(--e3) var(--e4) var(--e2) 0; }
td { border-top: 1px solid var(--lin); padding: var(--e3) var(--e4) var(--e3) 0; vertical-align: top; font-size: 15px; }
th:last-child, td:last-child { padding-right: 0; }
small { color: var(--pierre); font-size: 13px; }
.note { white-space: nowrap; }
.note strong { font-size: 20px; font-weight: 600; line-height: 1.2; }
.nom { min-width: 200px; }
.nom a { font-weight: 600; display: block; line-height: 1.35; }
.nom small { display: block; }
.nom .pret { color: var(--sarcelle); font-weight: 500; }
.raison { line-height: 1.45; }
.date { white-space: nowrap; color: var(--pierre); }
.statut { width: 176px; }
.statut small { display: block; margin-top: var(--e1); }
.statut .relance { color: var(--safran-fonce); font-weight: 500; }

/* Téléphone : chaque ligne devient un bloc, rien ne défile sur le côté. */
@media (max-width: 860px) {
  .groupes { display: grid; grid-template-columns: 1fr 1fr; }
  thead { display: none; }
  table, tbody { display: block; }
  tr { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: var(--e2) var(--e3); padding: var(--e4) 0; }
  tr + tr { border-top: 1px solid var(--lin); }
  td { border: 0; padding: 0; min-width: 0; }
  .nom { grid-area: 1 / 1; }
  .note { grid-area: 1 / 2; }
  .raison { grid-column: 1 / -1; }
  .date { display: none; }
  .statut { grid-column: 1 / -1; width: auto; }
}
</style>
