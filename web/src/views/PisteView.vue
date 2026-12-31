<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ExternalLink } from 'lucide-vue-next'
import { api } from '../api.js'
import { demanderConfirmation } from '../confirmation.js'
import { statutsPiste, typesPiste } from '../libelles.js'
import { jourLong, nombre, versNombre } from '../format.js'
import BoutonCopier from '../components/BoutonCopier.vue'
import TexteLiens from '../components/TexteLiens.vue'

// Une piste, ou le formulaire d'ajout quand il n'y a pas d'id.
const props = defineProps({ id: { type: String, default: '' } })
const router = useRouter()
const piste = ref(null)
const erreur = ref('')
const envoi = ref(false)
const edition = ref(!props.id)
const champs = ['nom', 'type', 'ville', 'statut', 'contact', 'source', 'raison', 'message']
const form = reactive({ nom: '', type: 'agence', ville: '', note: '', statut: 'a_contacter', contact: '', source: '', raison: '', message: '' })

if (props.id) api.get('/pistes').then((l) => {
  piste.value = l.find((p) => p.id === Number(props.id))
  if (!piste.value) erreur.value = 'Piste introuvable.'
}).catch((e) => { erreur.value = e.message })

function modifier() {
  for (const c of champs) form[c] = piste.value[c]
  form.note = piste.value.note == null ? '' : String(piste.value.note).replace('.', ',')
  edition.value = true
}

async function agir(f) {
  erreur.value = ''
  envoi.value = true
  try {
    await f()
  } catch (e) {
    erreur.value = e.message
  } finally {
    envoi.value = false
  }
}

function enregistrer() {
  const corps = Object.fromEntries(champs.map((c) => [c, form[c]]))
  if (form.note.trim()) {
    corps.note = versNombre(form.note)
    if (!(corps.note >= 0 && corps.note <= 10)) {
      erreur.value = 'La note va de 0 à 10.'
      return
    }
  } else if (piste.value?.note != null) {
    erreur.value = 'Donne une note de 0 à 10.'
    return
  }
  agir(async () => {
    if (!props.id) {
      const p = await api.post('/pistes', corps)
      router.replace(`/postuler/${p.id}`)
      return
    }
    piste.value = await api.put(`/pistes/${props.id}`, corps)
    edition.value = false
  })
}

const changerStatut = (statut) => agir(async () => { piste.value = await api.put(`/pistes/${props.id}`, { statut }) })

async function supprimer() {
  const ok = await demanderConfirmation({
    titre: `Supprimer « ${piste.value.nom} » ?`, message: 'Claude pourra la proposer de nouveau. Pour l\'éviter, choisis plutôt le statut « Écartée ».', action: 'Supprimer',
  })
  if (ok) agir(async () => { await api.del(`/pistes/${props.id}`); router.replace('/postuler') })
}
</script>

<template>
  <div class="pile etroit">
    <p v-if="erreur" class="erreur" role="alert">{{ erreur }}</p>
    <form v-if="edition" class="carte" @submit.prevent="enregistrer">
      <h1>{{ id ? 'Modifier la piste' : 'Ajouter une piste' }}</h1>
      <label>Nom <input v-model="form.nom" maxlength="160" required /></label>
      <div class="ligne-champs">
        <label>Type <select v-model="form.type"><option v-for="(nom, code) in typesPiste" :key="code" :value="code">{{ nom }}</option></select></label>
        <label>Statut <select v-model="form.statut"><option v-for="(nom, code) in statutsPiste" :key="code" :value="code">{{ nom }}</option></select></label>
        <label>Ville <input v-model="form.ville" maxlength="80" /></label>
        <label>Note sur 10 <input v-model="form.note" inputmode="decimal" /></label>
      </div>
      <label>Contact <input v-model="form.contact" maxlength="500" /></label>
      <label>Lien <input v-model="form.source" type="url" placeholder="https://" /></label>
      <label>Pour et contre <textarea v-model="form.raison" rows="3" maxlength="1000"></textarea></label>
      <label>Message à envoyer <textarea v-model="form.message" rows="8" maxlength="5000"></textarea></label>
      <div class="boutons">
        <button class="bouton principal" :disabled="envoi">Enregistrer</button>
        <button v-if="id" type="button" class="bouton secondaire" @click="edition = false">Annuler</button>
        <button v-if="id" type="button" class="bouton secondaire danger" @click="supprimer">Supprimer</button>
      </div>
    </form>

    <template v-else-if="piste">
      <div class="tete">
        <div class="pile-serree titre">
          <h1>{{ piste.nom }}</h1>
          <p class="aide">{{ typesPiste[piste.type] }}<template v-if="piste.ville">, {{ piste.ville }}</template>, trouvée le {{ jourLong(piste.trouvee_le) }}</p>
        </div>
        <p v-if="piste.note != null" class="note"><strong>{{ nombre(piste.note) }}</strong>/10</p>
      </div>
      <section class="carte pile">
        <label>Statut, depuis le {{ jourLong(piste.statut_le) }}
          <select :value="piste.statut" :disabled="envoi" @change="changerStatut($event.target.value)"><option v-for="(nom, code) in statutsPiste" :key="code" :value="code">{{ nom }}</option></select>
        </label>
        <div v-if="piste.raison"><h3>Pour et contre</h3><p>{{ piste.raison }}</p></div>
        <div v-if="piste.contact"><h3>Contact</h3><p><TexteLiens :texte="piste.contact" /></p></div>
        <div class="boutons">
          <a v-if="piste.source" class="bouton secondaire" :href="piste.source" target="_blank" rel="noopener noreferrer">Ouvrir la page <ExternalLink :size="16" aria-hidden="true" /></a>
          <button class="bouton secondaire" @click="modifier">Modifier</button>
        </div>
      </section>
      <section class="carte pile">
        <div class="tete"><h2>Message</h2><BoutonCopier v-if="piste.message" :texte="piste.message" /></div>
        <p v-if="piste.message" class="message">{{ piste.message }}</p>
        <p v-else class="aide">Aucun message préparé. Tu peux en écrire un avec « Modifier », ou le demander à Claude.</p>
      </section>
    </template>
  </div>
</template>

<style scoped>
.titre { flex: 1 1 240px; min-width: 0; }
.note { color: var(--pierre); }
.note strong { font-size: 32px; line-height: 1.1; font-weight: 600; color: var(--encre); }
.message { white-space: pre-wrap; }
</style>
