<script setup>
import { computed, onMounted, ref } from 'vue'
import { ExternalLink } from 'lucide-vue-next'
import { api } from '../api.js'
import { typesPost } from '../libelles.js'
import { aujourdhui, jourCourt, jourSemaine } from '../format.js'
import BoutonCopier from '../components/BoutonCopier.vue'

const posts = ref(null)
const erreur = ref('')
const vue = ref('propose')

onMounted(async () => {
  try {
    posts.value = await api.get('/posts')
  } catch (e) {
    erreur.value = e.message
  }
})

const vues = computed(() => [['propose', 'À publier'], ['publie', 'Publiés'], ['ecarte', 'Écartés']]
  .map(([code, nom]) => ({ code, nom, n: posts.value.filter((p) => p.statut === code).length })))

// À publier : du plus proche au plus lointain, les jours passés puis les sans date à la fin.
// Publiés et écartés : les plus récents d'abord.
const jours = computed(() => {
  const auj = aujourdhui()
  const groupes = new Map()
  for (const p of posts.value.filter((x) => x.statut === vue.value)) {
    const j = p.statut === 'publie' ? p.publie_le : p.jour
    groupes.set(j, [...(groupes.get(j) || []), p])
  }
  const l = [...groupes].map(([jour, textes]) => ({ jour, textes, passe: vue.value === 'propose' && jour !== '' && jour < auj }))
  if (vue.value !== 'propose') return l.sort((a, b) => b.jour.localeCompare(a.jour))
  return l.sort((a, b) => !a.jour - !b.jour || a.passe - b.passe || a.jour.localeCompare(b.jour))
})

async function changer(p, corps) {
  erreur.value = ''
  try {
    Object.assign(p, await api.put(`/posts/${p.id}`, corps))
  } catch (e) {
    erreur.value = e.message
  }
}
</script>

<template>
  <div class="pile">
    <div class="pile-serree">
      <h1>Textes pour LinkedIn</h1>
      <p class="aide">Claude en écrit le mardi et le jeudi. Tu choisis, tu copies et tu publies toi-même.</p>
    </div>
    <p v-if="erreur" class="erreur" role="alert">{{ erreur }}</p>

    <section v-if="posts && !posts.length" class="carte pile etroit">
      <h2>Aucun texte pour l'instant</h2>
      <p>Les prochains textes de Claude arriveront ici, avec leur jour de publication.</p>
      <div class="boutons"><RouterLink class="bouton secondaire" to="/reseau/ajouter">Ajouter un texte</RouterLink></div>
    </section>

    <template v-else-if="posts">
      <div class="bascule" role="group" aria-label="Statut">
        <button v-for="v in vues" :key="v.code" :aria-pressed="vue === v.code" @click="vue = v.code">{{ v.nom }} ({{ v.n }})</button>
      </div>
      <p v-if="!jours.length" class="aide">Aucun texte ici.</p>
      <section v-for="g in jours" :key="g.jour" class="pile jour">
        <div class="tete">
          <h2>{{ g.jour ? jourSemaine(g.jour) : 'Sans date' }}</h2>
          <p v-if="g.passe" class="passe">Jour passé</p>
          <p v-else-if="vue === 'propose' && g.jour && g.textes.length > 1" class="aide">{{ g.textes.length }} textes au choix</p>
        </div>
        <div class="textes">
          <article v-for="p in g.textes" :key="p.id" class="carte pile">
            <div class="pile-serree"><p class="aide">{{ typesPost[p.type] }}</p><h3>{{ p.sujet }}</h3></div>
            <p v-if="p.remarque" class="remarque"><strong>Avant de publier :</strong> {{ p.remarque }}</p>
            <p class="texte">{{ p.texte }}</p>
            <p v-if="p.image" class="aide"><strong>Image :</strong> {{ p.image }}</p>
            <div class="boutons bas">
              <BoutonCopier :texte="p.texte" nom="Copier le texte" />
              <button v-if="p.statut === 'propose'" class="bouton principal" @click="changer(p, { statut: 'publie' })">Je l'ai publié</button>
              <button v-else class="bouton secondaire" @click="changer(p, { statut: 'propose' })">Remettre à publier</button>
            </div>
            <div class="liens">
              <label v-if="p.statut === 'propose'">Jour <input type="date" :value="p.jour" :aria-label="`Jour de publication de ${p.sujet}`" @change="changer(p, { jour: $event.target.value })" /></label>
              <RouterLink class="lien-bouton" :to="`/reseau/${p.id}`">Modifier</RouterLink>
              <a v-if="p.source" class="lien-bouton" :href="p.source" target="_blank" rel="noopener noreferrer">Source <ExternalLink :size="14" aria-hidden="true" /></a>
              <button v-if="p.statut === 'propose'" class="lien-bouton danger" @click="changer(p, { statut: 'ecarte' })">Écarter</button>
            </div>
            <p class="aide">Proposé le {{ jourCourt(p.propose_le) }}</p>
          </article>
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
.jour { margin-top: var(--e2); }
.textes { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 320px), 1fr)); gap: var(--e4); align-items: start; }
.texte { white-space: pre-wrap; }
.remarque { background: var(--safran-clair); color: var(--safran-fonce); padding: var(--e2) var(--e3); border-radius: var(--rayon); font-size: 14px; }
.passe { color: var(--safran-fonce); font-size: 14px; font-weight: 500; }
strong { font-weight: 600; }
.bas .bouton { flex: 1 1 auto; }
.liens { display: flex; flex-wrap: wrap; align-items: center; gap: var(--e2) var(--e4); }
.liens label { display: flex; align-items: center; gap: var(--e2); }
.liens input { width: auto; }
</style>
