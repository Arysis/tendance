<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api.js'
import { session, deconnecter } from '../session.js'
import { demanderConfirmation } from '../confirmation.js'

const router = useRouter()
const claude = ref(null)
const erreur = ref('')
const copie = ref(false)
const mdp = reactive({ actuel: '', nouveau: '' })
const etatMdp = reactive({ erreur: '', ok: false, envoi: false })
const date = (iso) => new Date(iso).toLocaleDateString('fr-FR', { day: 'numeric', month: 'long', year: 'numeric' })

const charger = async () => { claude.value = await api.get('/claude') }
onMounted(() => charger().catch((e) => { erreur.value = e.message }))

async function copier() {
  try {
    await navigator.clipboard.writeText(claude.value.adresse)
    copie.value = true
  } catch {
    erreur.value = "La copie n'a pas marché : sélectionne l'adresse à la main."
  }
}

async function couper() {
  const ok = await demanderConfirmation({
    titre: "Couper l'accès de Claude ?", message: 'Il ne pourra plus rien envoyer ni lire ici. Tu pourras le reconnecter ensuite.', action: 'Couper',
  })
  if (!ok) return
  try {
    await api.del('/claude')
    await charger()
  } catch (e) {
    erreur.value = e.message
  }
}

async function changerMdp() {
  Object.assign(etatMdp, { erreur: '', ok: false, envoi: true })
  try {
    await api.put('/me/mot-de-passe', { ...mdp })
    Object.assign(mdp, { actuel: '', nouveau: '' })
    etatMdp.ok = true
    await charger()
  } catch (e) {
    etatMdp.erreur = e.message
  } finally {
    etatMdp.envoi = false
  }
}

async function sortir() {
  try {
    await deconnecter()
    router.push('/connexion')
  } catch (e) {
    erreur.value = e.message
  }
}
</script>

<template>
  <div class="pile etroit">
    <h1>Réglages</h1>
    <p v-if="erreur" class="erreur" role="alert">{{ erreur }}</p>

    <section v-if="claude" class="carte pile">
      <div class="pile-serree">
        <h2>Claude</h2>
        <p class="aide">Un seul connecteur pour Tendance, Postuler et Réseau : Claude y ajoute ses chiffres, ses pistes et ses textes.</p>
      </div>
      <ol>
        <li>Copie cette adresse.</li>
        <li>Dans Claude, ouvre Paramètres, puis Connecteurs, puis « Ajouter un connecteur personnalisé ».</li>
        <li>Nomme-le Tendance, colle l'adresse, puis autorise l'accès.</li>
      </ol>
      <div class="adresse">
        <input :value="claude.adresse" readonly aria-label="Adresse du connecteur" @focus="$event.target.select()" />
        <button class="bouton principal" @click="copier">{{ copie ? 'Copiée' : 'Copier' }}</button>
      </div>
      <template v-if="claude.acces.length">
        <ul>
          <li v-for="a in claude.acces" :key="a.id">
            {{ a.client }} connecté le {{ date(a.cree_le) }}<template v-if="a.utilise_le">, utilisé le {{ date(a.utilise_le) }}</template>
          </li>
        </ul>
        <button class="bouton secondaire danger seul" @click="couper">Couper l'accès de Claude</button>
      </template>
      <p v-else class="aide">Claude n'est pas connecté.</p>
    </section>

    <section class="carte pile">
      <h2>Installer l'application</h2>
      <p>Sur Android ou ordinateur : menu du navigateur, puis « Installer ». Sur iPhone : Partager, puis « Sur l'écran d'accueil ».</p>
    </section>

    <section class="carte pile">
      <div class="pile-serree"><h2>Compte</h2><p class="aide">{{ session.user?.email }}</p></div>
      <form @submit.prevent="changerMdp">
        <input class="cache" type="email" autocomplete="username" :value="session.user?.email" readonly tabindex="-1" aria-hidden="true" />
        <div class="ligne-champs">
          <label>Mot de passe actuel <input v-model="mdp.actuel" type="password" autocomplete="current-password" required /></label>
          <label>Nouveau mot de passe <input v-model="mdp.nouveau" type="password" autocomplete="new-password" minlength="10" required /></label>
        </div>
        <p class="aide">10 caractères au moins. Tes autres appareils et Claude seront déconnectés.</p>
        <p v-if="etatMdp.erreur" class="erreur" role="alert">{{ etatMdp.erreur }}</p>
        <p v-if="etatMdp.ok" class="succes" role="status">Mot de passe changé.</p>
        <button class="bouton secondaire seul" :disabled="etatMdp.envoi">Changer le mot de passe</button>
      </form>
      <button class="bouton secondaire seul" @click="sortir">Se déconnecter</button>
    </section>
  </div>
</template>

<style scoped>
ol, ul { margin: 0; padding-left: 20px; display: grid; gap: var(--e1); }
.adresse { display: flex; gap: var(--e2); }
.seul { justify-self: start; }
.cache { display: none; }
</style>
