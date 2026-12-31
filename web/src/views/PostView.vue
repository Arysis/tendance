<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api.js'
import { demanderConfirmation } from '../confirmation.js'
import { statutsPost, typesPost } from '../libelles.js'

const props = defineProps({ id: { type: String, default: '' } })
const router = useRouter()
const erreur = ref('')
const envoi = ref(false)
const charge = ref(!props.id)
const form = reactive({ sujet: '', type: 'activite', texte: '', image: '', source: '', remarque: '', jour: '', statut: 'propose' })

if (props.id) api.get('/posts').then((l) => {
  const p = l.find((x) => x.id === Number(props.id))
  if (!p) throw new Error('Texte introuvable.')
  for (const c in form) form[c] = p[c]
  charge.value = true
}).catch((e) => { erreur.value = e.message })

async function agir(f) {
  erreur.value = ''
  envoi.value = true
  try {
    await f()
    router.push('/reseau')
  } catch (e) {
    erreur.value = e.message
  } finally {
    envoi.value = false
  }
}

const enregistrer = () => agir(() => (props.id ? api.put(`/posts/${props.id}`, { ...form }) : api.post('/posts', { ...form })))

async function supprimer() {
  const ok = await demanderConfirmation({
    titre: `Supprimer « ${form.sujet} » ?`, message: 'Claude pourra reprendre ce sujet. Pour l\'éviter, écarte-le plutôt.', action: 'Supprimer',
  })
  if (ok) agir(() => api.del(`/posts/${props.id}`))
}
</script>

<template>
  <div class="pile etroit">
    <p v-if="erreur" class="erreur" role="alert">{{ erreur }}</p>
    <form v-if="charge" class="carte" @submit.prevent="enregistrer">
      <h1>{{ id ? 'Modifier le texte' : 'Ajouter un texte' }}</h1>
      <label>Sujet <input v-model="form.sujet" maxlength="160" required /></label>
      <div class="ligne-champs">
        <label>Type <select v-model="form.type"><option v-for="(nom, code) in typesPost" :key="code" :value="code">{{ nom }}</option></select></label>
        <label>Jour de publication <input v-model="form.jour" type="date" /></label>
        <label v-if="id">Statut <select v-model="form.statut"><option v-for="(nom, code) in statutsPost" :key="code" :value="code">{{ nom }}</option></select></label>
      </div>
      <label>Texte <textarea v-model="form.texte" rows="14" maxlength="3000" required></textarea></label>
      <label>Idée d'image <input v-model="form.image" maxlength="500" /></label>
      <label>Source <input v-model="form.source" type="url" placeholder="https://" /></label>
      <label>À vérifier avant de publier <textarea v-model="form.remarque" rows="2" maxlength="1000"></textarea></label>
      <div class="boutons">
        <button class="bouton principal" :disabled="envoi">Enregistrer</button>
        <RouterLink class="bouton secondaire" to="/reseau">Annuler</RouterLink>
        <button v-if="id" type="button" class="bouton secondaire danger" @click="supprimer">Supprimer</button>
      </div>
    </form>
  </div>
</template>
