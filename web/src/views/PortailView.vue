<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ArrowLeft, ArrowRight, ExternalLink, Settings } from 'lucide-vue-next'
import { api } from '../api.js'
import { ranger } from '../applications.js'

const resume = ref(null)
const apps = ref(ranger([]))
const charge = ref(false)
const erreur = ref('')
const edition = ref(false)
const pris = ref(null) // code du carré tenu par le doigt ou la souris
const carres = {}
const icone = { 'stroke-width': 1.75, 'aria-hidden': 'true' }

onMounted(async () => {
  try {
    const p = await api.get('/portail')
    resume.value = p.resume
    apps.value = ranger(p.ordre)
  } catch (e) {
    erreur.value = e.message // les liens marchent quand même, dans l'ordre d'origine
  } finally {
    charge.value = true
  }
})

const codes = computed(() => apps.value.map((a) => a.code))
// Les carrés gardent leur place dans la page pendant le geste : seul « order » change. Déplacer
// l'élément tenu couperait le geste sur téléphone.
const rang = (code) => codes.value.indexOf(code)

function deplacer(code, vers) {
  const l = [...apps.value]
  const de = rang(code)
  if (vers < 0 || vers >= l.length || vers === de) return
  l.splice(vers, 0, ...l.splice(de, 1))
  apps.value = l
}

function saisir(e, code) {
  if (!edition.value || e.button || e.target.closest('button')) return
  e.preventDefault()
  pris.value = code
  window.addEventListener('pointermove', bouger)
  window.addEventListener('pointerup', lacher)
  window.addEventListener('pointercancel', lacher)
}

function bouger(e) {
  const dessous = codes.value.find((c) => {
    const r = carres[c].getBoundingClientRect()
    return e.clientX >= r.left && e.clientX <= r.right && e.clientY >= r.top && e.clientY <= r.bottom
  })
  if (dessous && dessous !== pris.value) deplacer(pris.value, rang(dessous))
}

function lacher() {
  pris.value = null
  window.removeEventListener('pointermove', bouger)
  window.removeEventListener('pointerup', lacher)
  window.removeEventListener('pointercancel', lacher)
}
onBeforeUnmount(lacher)

let avant = []
function organiser() {
  avant = apps.value
  edition.value = true
}
function annuler() {
  apps.value = avant
  edition.value = false
}
async function terminer() {
  erreur.value = ''
  try {
    if (codes.value.join() !== avant.map((a) => a.code).join()) await api.put('/portail', { ordre: codes.value })
    edition.value = false
  } catch (e) {
    erreur.value = e.message
  }
}
</script>

<template>
  <div class="pile">
    <div class="tete">
      <h1>Applications</h1>
      <div v-if="edition" class="boutons">
        <button class="bouton secondaire" @click="annuler">Annuler</button>
        <button class="bouton principal" @click="terminer">Terminer</button>
      </div>
      <button v-else class="bouton secondaire" :disabled="!resume" @click="organiser">Organiser</button>
    </div>
    <p v-if="erreur" class="erreur" role="alert">{{ erreur }}</p>
    <p v-if="edition" class="aide">Glisse un carré à la place que tu veux, ou utilise ses flèches.</p>

    <ul v-if="charge" :class="{ edition }">
      <li
        v-for="a in edition ? ranger([]) : apps" :key="a.code" :ref="(el) => { carres[a.code] = el }"
        :class="{ pris: pris === a.code }" :style="{ order: rang(a.code) }" @pointerdown="saisir($event, a.code)"
      >
        <component :is="edition ? 'div' : a.url ? 'a' : 'RouterLink'" class="carre" v-bind="edition ? {} : a.url ? { href: a.url } : { to: a.vers }">
          <span class="haut"><span class="icone"><component :is="a.icone" :size="26" v-bind="icone" /></span>
            <ExternalLink v-if="a.url && !edition" :size="16" v-bind="icone" class="dehors" /></span>
          <span class="textes">
            <strong>{{ a.nom }}</strong>
            <small v-if="!edition && (resume || a.url)">{{ a.info(resume) }}</small>
          </span>
          <span v-if="edition" class="fleches">
            <button :disabled="rang(a.code) === 0" :aria-label="`Avancer ${a.nom}`" @click="deplacer(a.code, rang(a.code) - 1)"><ArrowLeft :size="20" v-bind="icone" /></button>
            <button :disabled="rang(a.code) === apps.length - 1" :aria-label="`Reculer ${a.nom}`" @click="deplacer(a.code, rang(a.code) + 1)"><ArrowRight :size="20" v-bind="icone" /></button>
          </span>
        </component>
      </li>
    </ul>
    <RouterLink v-if="!edition" to="/reglages" class="reglages"><Settings :size="20" v-bind="icone" />Réglages et connexion de Claude</RouterLink>
  </div>
</template>

<style scoped>
ul { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 190px)); gap: var(--e3); }
.carre {
  display: flex; flex-direction: column; justify-content: space-between; gap: var(--e2); aspect-ratio: 1; padding: var(--e4);
  background: var(--blanc); border: 1px solid var(--lin); border-radius: var(--rayon); color: var(--encre); text-decoration: none;
  transition: border-color var(--duree) ease-out;
}
.carre:hover { border-color: var(--sarcelle); color: var(--encre); }
.haut { display: flex; justify-content: space-between; align-items: flex-start; }
.icone { display: grid; place-items: center; width: 48px; height: 48px; background: var(--sarcelle-clair); color: var(--sarcelle); border-radius: var(--rayon); }
.dehors { color: var(--pierre); }
.textes { display: grid; gap: 2px; }
strong { font: 600 18px/1.25 var(--police-titre); }
small { color: var(--pierre); font-size: 13px; line-height: 1.35; }
.edition li { touch-action: none; user-select: none; -webkit-user-select: none; cursor: grab; }
.edition .carre { border-style: dashed; border-color: var(--pierre); }
.edition .pris { cursor: grabbing; }
.edition .pris .carre { border: 2px solid var(--sarcelle); background: var(--sarcelle-clair); box-shadow: var(--ombre); }
.fleches { display: flex; justify-content: space-between; margin: 0 calc(-1 * var(--e2)) calc(-1 * var(--e2)); }
.fleches button {
  width: 44px; height: 44px; display: grid; place-items: center; border: 0; background: none; color: var(--sarcelle);
  border-radius: var(--rayon); cursor: pointer;
}
.fleches button:hover:not(:disabled) { background: var(--sarcelle-clair); }
.fleches button:disabled { color: #a8a29e; cursor: default; }
.reglages { display: inline-flex; align-items: center; gap: var(--e2); min-height: 44px; justify-self: start; font-weight: 500; }
@media (max-width: 640px) { ul { grid-template-columns: 1fr 1fr; } }
</style>
