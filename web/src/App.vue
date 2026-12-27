<script setup>
import { useRoute } from 'vue-router'
import { TrendingUp, List, Plus, Settings } from 'lucide-vue-next'
import LogoTendance from './components/LogoTendance.vue'
import FenetreConfirmation from './components/FenetreConfirmation.vue'

const route = useRoute()
const icone = { size: 22, 'stroke-width': 1.75, 'aria-hidden': 'true' }
</script>

<template>
  <header class="entete" :class="{ seul: route.meta.seul }">
    <div class="largeur">
      <RouterLink to="/" class="logo-lien" aria-label="Tendance, classement"><LogoTendance /></RouterLink>
      <nav v-if="!route.meta.seul" class="menu" aria-label="Navigation principale">
        <RouterLink to="/" exact-active-class="ici"><TrendingUp v-bind="icone" /><span>Classement</span></RouterLink>
        <RouterLink to="/sujets" active-class="ici" :class="{ ici: route.path.startsWith('/sujets') }"><List v-bind="icone" /><span>Sujets</span></RouterLink>
        <RouterLink to="/ajouter" active-class="ici"><Plus v-bind="icone" /><span>Ajouter</span></RouterLink>
        <RouterLink to="/reglages" active-class="ici"><Settings v-bind="icone" /><span>Réglages</span></RouterLink>
      </nav>
    </div>
  </header>
  <main class="largeur contenu"><RouterView /></main>
  <FenetreConfirmation />
</template>

<style scoped>
.entete { border-bottom: 1px solid var(--lin); background: var(--blanc); padding-top: env(safe-area-inset-top); }
.entete .largeur { display: flex; align-items: center; justify-content: space-between; min-height: 60px; gap: var(--e5); }
.logo-lien { text-decoration: none; color: var(--encre); display: inline-flex; align-items: center; min-height: 44px; }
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
