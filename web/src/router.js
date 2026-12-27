import { createRouter, createWebHistory } from 'vue-router'
import { quandDeconnecte } from './api.js'
import { session, chargerSession } from './session.js'
import { site } from '../theme.js'
import ClassementView from './views/ClassementView.vue'

// Tout demande d'être connecté, sauf meta.public. meta.seul : page sans menu.
const routes = [
  { path: '/', component: ClassementView, meta: { titre: null } },
  { path: '/sujets', component: () => import('./views/SujetsView.vue'), meta: { titre: 'Sujets' } },
  { path: '/sujets/:id(\\d+)', component: () => import('./views/SujetView.vue'), props: true, meta: { titre: 'Sujet' } },
  { path: '/ajouter', component: () => import('./views/AjouterView.vue'), meta: { titre: 'Ajouter un relevé' } },
  { path: '/reglages', component: () => import('./views/ReglagesView.vue'), meta: { titre: 'Réglages' } },
  { path: '/autoriser-claude', component: () => import('./views/AutoriserClaudeView.vue'), meta: { titre: 'Autoriser Claude', seul: true } },
  { path: '/connexion', component: () => import('./views/ConnexionView.vue'), meta: { titre: 'Connexion', public: true, seul: true } },
  { path: '/:chemin(.*)*', component: () => import('./views/IntrouvableView.vue'), meta: { titre: 'Page introuvable' } },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: (to, from, garde) => garde || { top: 0 },
})

// suiteSure : une adresse de l'app où revenir après la connexion, jamais un autre site.
export function suiteSure(suite) {
  return typeof suite === 'string' && /^\/(?![/\\])/.test(suite) ? suite : null
}

router.beforeEach(async (to) => {
  if (!session.charge) await chargerSession()
  if (to.meta.public) return session.user ? suiteSure(to.query.suite) || '/' : true
  if (!session.user) return { path: '/connexion', query: to.fullPath === '/' ? {} : { suite: to.fullPath } }
  return true
})

router.afterEach((to) => {
  document.title = to.meta.titre ? `${to.meta.titre} · ${site.nom}` : site.nom
})

quandDeconnecte(() => {
  session.user = null
  router.push({ path: '/connexion', query: { suite: router.currentRoute.value.fullPath } })
})

export default router
