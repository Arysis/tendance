<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { LayoutGrid } from 'lucide-vue-next'
import { application } from './applications.js'
import FenetreConfirmation from './components/FenetreConfirmation.vue'

const route = useRoute()
const app = computed(() => application(route.meta.app))
const icone = { size: 22, 'stroke-width': 1.75, 'aria-hidden': 'true' }
// L'entrée du menu la plus précise pour cette page : /tendance/sujets/3 allume « Sujets ».
const ici = computed(() => app.value?.menu.filter((m) => route.path === m.vers || route.path.startsWith(`${m.vers}/`)).at(-1)?.vers)
</script>

<template>
  <header class="entete" :class="{ seul: route.meta.seul }">
    <div class="largeur">
      <RouterLink :to="app?.vers || '/'" class="logo">
        <span class="carreau"><component :is="app?.icone || LayoutGrid" :size="18" :stroke-width="2.25" aria-hidden="true" /></span>{{ app?.nom || 'Portail' }}
      </RouterLink>
      <nav v-if="!route.meta.seul && route.path !== '/'" class="menu" aria-label="Navigation principale">
        <RouterLink to="/" active-class="" exact-active-class=""><LayoutGrid v-bind="icone" /><span>Portail</span></RouterLink>
        <RouterLink v-for="m in app?.menu" :key="m.vers" :to="m.vers" active-class="" exact-active-class="" :class="{ ici: ici === m.vers }">
          <component :is="m.icone" v-bind="icone" /><span>{{ m.nom }}</span>
        </RouterLink>
      </nav>
    </div>
  </header>
  <main class="largeur contenu"><RouterView /></main>
  <FenetreConfirmation />
</template>

<style scoped>
.entete { border-bottom: 1px solid var(--lin); background: var(--blanc); padding-top: env(safe-area-inset-top); }
.entete .largeur { display: flex; align-items: center; justify-content: space-between; min-height: 60px; gap: var(--e5); }
.logo {
  display: inline-flex; align-items: center; gap: var(--e2); min-height: 44px; color: var(--encre); text-decoration: none;
  font: 700 19px var(--police-titre); letter-spacing: -0.01em;
}
.logo:hover { color: var(--encre); }
.carreau { display: grid; place-items: center; width: 28px; height: 28px; background: var(--sarcelle); color: var(--blanc); border-radius: var(--rayon); }
.menu { display: flex; gap: var(--e1); }
.menu a {
  display: inline-flex; align-items: center; gap: var(--e2); min-height: 44px; padding: 0 var(--e3);
  color: var(--pierre); text-decoration: none; font-weight: 500; font-size: 15px; border-radius: var(--rayon);
}
.menu a:hover { color: var(--encre); }
.menu a.ici { color: var(--sarcelle); background: var(--sarcelle-clair); }
.contenu { padding-top: var(--e5); padding-bottom: var(--e7); }

/* Téléphone : le menu passe en bas, sous le pouce. */
@media (max-width: 640px) {
  .menu {
    position: fixed; inset: auto 0 0; z-index: 10; gap: 0; justify-content: space-around;
    background: var(--blanc); border-top: 1px solid var(--lin);
    padding: var(--e1) var(--e1) calc(var(--e1) + env(safe-area-inset-bottom));
  }
  .menu a { flex: 1; flex-direction: column; gap: 2px; justify-content: center; padding: var(--e1) 0; font-size: 12px; min-height: 52px; }
  .entete .largeur { min-height: 52px; }
  .contenu { padding-top: var(--e4); padding-bottom: calc(88px + env(safe-area-inset-bottom)); }
}
</style>
