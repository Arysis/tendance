// Noms affichés. Les codes viennent de l'API (api/internal/httpapi/saisies.go).
export const categories = {
  jeux: 'Jeux',
  web: 'Web et applications',
  reseaux: 'Réseaux sociaux',
  mobile: 'Applis mobiles',
  produits: 'Produits numériques',
  extensions: 'Extensions',
  financement: 'Financement participatif',
  regles: 'Règles et changements',
  autre: 'Autre',
}

export const statuts = {
  nouveau: { nom: 'Nouveau', aide: 'On en parle depuis moins de 7 jours.' },
  repart: { nom: 'Repart', aide: 'Un sujet ancien ou retombé qui remonte de 30 % ou plus.' },
  hausse: { nom: 'En hausse', aide: '10 % de plus ou davantage, sur un mois au plus.' },
  stable: { nom: 'Stable', aide: 'Entre 10 % de moins et 10 % de plus.' },
  baisse: { nom: 'En baisse', aide: '10 % de moins ou davantage.' },
  a_suivre: { nom: 'À suivre', aide: 'Pas encore assez de relevés pour comparer.' },
  ancien: { nom: 'Sans relevé récent', aide: 'Aucun relevé depuis un mois.' },
}
