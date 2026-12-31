# DESIGN.md

Même famille que Microdash : mêmes polices, même fond papier, mêmes gris. Toutes les valeurs sont des variables dans `web/src/style.css`.

- **Couleur principale** : sarcelle, pour les boutons, les liens et les courbes. Le safran signale ce qui monte, le bleu ce qui est nouveau, la brique les erreurs et les suppressions.
- **Arrondis** : 6 px sur trois coins, le coin bas gauche reste droit (`--rayon`). Pas de pilule, pas de gros arrondi.
- **Mouvement** : seulement des transitions de couleur de 150 ms. Aucune animation d'apparition ni de défilement.
- **L'utile d'abord** : le nom, le chiffre et la hausse se lisent sans cliquer ni survoler. Les deux classements tiennent côte à côte sur ordinateur.
- **Courbes** : une seule série par graphique, échelle à partir de zéro, chiffres aussi dans un tableau.
- **Statuts** : toujours une icône et un mot, jamais la couleur seule.
- **Textes** : français, tutoiement, phrases courtes. Pas de tiret long, pas d'emoji.
- **Portail** : de petits carrés, une icône, un nom et une seule information. Deux par ligne sur téléphone.
- **Téléphone** : menu en bas, zones à toucher de 44 px, aucun défilement horizontal à 375 px.
- **Polices** : Bricolage Grotesque (titres) et IBM Plex Sans (texte), servies par l'app.
