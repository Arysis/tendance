import { createRouter, createWebHistory } from 'vue-router'
import { quandDeconnecte } from './api.js'
import { session, chargerSession } from './session.js'
import { site } from '../theme.js'
import PortailView from './views/PortailView.vue'

// Tout demande d'être connecté, sauf meta.public. meta.seul : page sans menu.
// meta.app : l'application (applications.js) dont la page montre le nom et le menu.
const tendance = (titre) => ({ titre, app: 'tendance' })
const postuler = (titre) => ({ titre, app: 'postuler' })
const reseau = (titre) => ({ titre, app: 'reseau' })
const routes = [
  { path: '/', component: PortailView, meta: { titre: null } },
  { path: '/tendance', component: () => import('./views/ClassementView.vue'), meta: tendance('Classement') },
  { path: '/tendance/sujets', component: () => import('./views/SujetsView.vue'), meta: tendance('Sujets') },
  { path: '/tendance/sujets/:id(\\d+)', component: () => import('./views/SujetView.vue'), props: true, meta: tendance('Sujet') },
  { path: '/tendance/ajouter', component: () => import('./views/AjouterView.vue'), meta: tendance('Ajouter un relevé') },
  { path: '/postuler', component: () => import('./views/PistesView.vue'), meta: postuler('Postuler') },
  { path: '/postuler/ajouter', component: () => import('./views/PisteView.vue'), meta: postuler('Ajouter une piste') },
  { path: '/postuler/:id(\\d+)', component: () => import('./views/PisteView.vue'), props: true, meta: postuler('Piste') },
  { path: '/reseau', component: () => import('./views/PostsView.vue'), meta: reseau('Réseau') },
  { path: '/reseau/ajouter', component: () => import('./views/PostView.vue'), meta: reseau('Ajouter un texte') },
  { path: '/reseau/:id(\\d+)', component: () => import('./views/PostView.vue'), props: true, meta: reseau('Modifier un texte') },
  // Adresses d'avant le portail.
  { path: '/sujets/:id(\\d+)?', redirect: (a) => `/tendance/sujets${a.params.id ? `/${a.params.id}` : ''}` },
  { path: '/ajouter', redirect: '/tendance/ajouter' },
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
