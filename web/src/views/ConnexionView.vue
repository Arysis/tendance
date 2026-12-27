<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api.js'
import { session } from '../session.js'
import { suiteSure } from '../router.js'

// Au premier lancement, la page crée le compte ; ensuite, elle connecte.
const router = useRouter()
const route = useRoute()
const creation = ref(null)
const form = reactive({ email: '', mot_de_passe: '', code: '' })
const erreur = ref('')
const envoi = ref(false)

onMounted(async () => {
  try {
    creation.value = !(await api.get('/auth/etat')).compte
  } catch (e) {
    erreur.value = e.message
  }
})

async function valider() {
  erreur.value = ''
  envoi.value = true
  try {
    const { email, mot_de_passe, code } = form
    session.user = creation.value
      ? await api.post('/auth/register', { email, mot_de_passe, code })
      : await api.post('/auth/login', { email, mot_de_passe })
    router.push(suiteSure(route.query.suite) || '/')
  } catch (e) {
    erreur.value = e.message
  } finally {
    envoi.value = false
  }
}
</script>

<template>
  <section class="carte pile cadre">
    <template v-if="creation !== null">
      <div class="pile-serree">
        <h1>{{ creation ? 'Créer ton compte' : 'Connexion' }}</h1>
        <p v-if="creation" class="aide">Cette application n'a qu'un compte : le tien.</p>
      </div>
      <form @submit.prevent="valider">
        <label>E-mail <input v-model="form.email" type="email" autocomplete="username" required /></label>
        <label>Mot de passe
          <input v-model="form.mot_de_passe" type="password" :autocomplete="creation ? 'new-password' : 'current-password'" :minlength="creation ? 10 : undefined" required />
          <small v-if="creation">10 caractères au moins.</small>
        </label>
        <label v-if="creation">Code d'installation
          <input v-model="form.code" autocomplete="off" spellcheck="false" required />
          <small>Il est dans le fichier .env du serveur, à la ligne CODE_INSTALLATION.</small>
        </label>
        <p v-if="erreur" class="erreur" role="alert">{{ erreur }}</p>
        <button class="bouton principal" :disabled="envoi">{{ creation ? 'Créer mon compte' : 'Se connecter' }}</button>
      </form>
    </template>
    <p v-else-if="erreur" class="erreur" role="alert">{{ erreur }}</p>
  </section>
</template>

<style scoped>
.cadre { max-width: 420px; margin: var(--e5) auto 0; }
</style>
