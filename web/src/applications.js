import { Briefcase, List, MessageSquareText, Plus, TrendingUp, Wallet } from 'lucide-vue-next'

// Les carrés du portail. « vers » : une page d'ici. « url » : un autre site.
// Déplacer une application ailleurs : remplacer « vers » par « url ». En ajouter une : une ligne de
// plus, elle arrive à la fin du portail. Ne pas changer un code : l'ordre choisi s'en sert.
const pluriel = (n, un, des) => `${n} ${n > 1 ? des : un}`
const jour = (iso) => new Date(`${iso}T00:00:00`).toLocaleDateString('fr-FR', { day: 'numeric', month: 'long' })

export const applications = [
  {
    code: 'tendance', nom: 'Tendance', icone: TrendingUp, vers: '/tendance',
    info: (r) => pluriel(r.sujets, 'sujet suivi', 'sujets suivis'),
    menu: [
      { vers: '/tendance', nom: 'Classement', icone: TrendingUp },
      { vers: '/tendance/sujets', nom: 'Sujets', icone: List },
      { vers: '/tendance/ajouter', nom: 'Ajouter', icone: Plus },
    ],
  },
  {
    code: 'postuler', nom: 'Postuler', icone: Briefcase, vers: '/postuler',
    info: (r) => (r.a_relancer ? `${r.a_relancer} à relancer, ` : '') + `${r.a_contacter} à contacter`,
    menu: [
      { vers: '/postuler', nom: 'Pistes', icone: Briefcase },
      { vers: '/postuler/ajouter', nom: 'Ajouter', icone: Plus },
    ],
  },
  {
    code: 'reseau', nom: 'Réseau', icone: MessageSquareText, vers: '/reseau',
    info: (r) => (r.prochain_le ? `Post le ${jour(r.prochain_le)}` : r.textes ? pluriel(r.textes, 'texte prêt', 'textes prêts') : 'Aucun texte prêt'),
    menu: [
      { vers: '/reseau', nom: 'Textes', icone: MessageSquareText },
      { vers: '/reseau/ajouter', nom: 'Ajouter', icone: Plus },
    ],
  },
  { code: 'microdash', nom: 'Microdash', icone: Wallet, url: 'https://microdash.estebandimascio.fr', info: () => 'Ouvre un autre site' },
]

export const application = (code) => applications.find((a) => a.code === code)

// ranger met les applications dans l'ordre choisi ; celles qu'il ne connaît pas vont à la fin.
export function ranger(ordre) {
  const place = (a) => { const i = ordre.indexOf(a.code); return i < 0 ? ordre.length : i }
  return [...applications].sort((a, b) => place(a) - place(b))
}
