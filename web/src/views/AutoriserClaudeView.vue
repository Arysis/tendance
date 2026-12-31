<script setup>
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { Check, X } from 'lucide-vue-next'
import { api } from '../api.js'

// Page d'autorisation OAuth : Claude y envoie la personne, qui accepte ou refuse.
const route = useRoute()
const champs = ['client_id', 'redirect_uri', 'response_type', 'code_challenge', 'code_challenge_method', 'state', 'scope', 'resource']
const demande = Object.fromEntries(champs.map((c) => [c, typeof route.query[c] === 'string' ? route.query[c] : '']))
const client = ref('')
const retour = ref('')
const erreur = ref('')
const charge = ref(false)
const envoi = ref(false)
const icone = { size: 20, 'stroke-width': 1.75, 'aria-hidden': 'true' }

const peut = [
  'Tendance : lire et ajouter des relevés, modifier un sujet',
  'Postuler : lire, ajouter, modifier et supprimer des pistes',
  'Réseau : lire, ajouter, modifier et supprimer des textes',
]
const nePeutPas = ['Envoyer un message ou publier à ta place', 'Supprimer un sujet entier de Tendance', 'Changer ton mot de passe']

onMounted(async () => {
  try {
    const d = await api.get('/oauth/demande?' + new URLSearchParams(demande))
    client.value = d.client
    retour.value = d.retour
  } catch (e) {
    erreur.value = e.message
  } finally {
    charge.value = true
  }
})

async function repondre(autoriser) {
  erreur.value = ''
  envoi.value = true
  try {
    const { redirection } = await api.post('/oauth/autoriser', { ...demande, autoriser })
    window.location.assign(redirection)
  } catch (e) {
    erreur.value = e.message
    envoi.value = false
  }
}
</script>

<template>
  <section v-if="charge" class="carte pile cadre">
    <template v-if="client">
      <div class="pile-serree">
        <h1>Autoriser {{ client }} ?</h1>
        <p class="aide">Tu reviendras ensuite sur {{ retour }}.</p>
      </div>
      <ul>
        <li v-for="p in peut" :key="p"><Check v-bind="icone" class="oui" />{{ p }}</li>
        <li v-for="p in nePeutPas" :key="p"><X v-bind="icone" class="non" />Ne peut pas : {{ p.charAt(0).toLowerCase() + p.slice(1) }}</li>
      </ul>
      <p class="aide">Tu peux couper cet accès à tout moment dans Réglages.</p>
      <p v-if="erreur" class="erreur" role="alert">{{ erreur }}</p>
      <div class="boutons">
        <button class="bouton principal" :disabled="envoi" @click="repondre(true)">Autoriser</button>
        <button class="bouton secondaire" :disabled="envoi" @click="repondre(false)">Refuser</button>
      </div>
    </template>
    <template v-else>
      <h1>Connexion impossible</h1>
      <p class="erreur" role="alert">{{ erreur }}</p>
      <RouterLink to="/">Retour au portail</RouterLink>
    </template>
  </section>
</template>

<style scoped>
.cadre { max-width: 460px; margin: var(--e5) auto 0; }
ul { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--e3); }
li { display: flex; gap: var(--e3); }
li svg { flex-shrink: 0; margin-top: 2px; }
.oui { color: var(--sarcelle); }
.non { color: var(--pierre); }
</style>
