# Tendance : consignes pour Claude

- Le README décrit les fonctions, les règles de calcul et les outils MCP : le mettre à jour avec tout changement visible.
- Interface : suivre `DESIGN.md`. Textes en français, tutoiement.
- Un outil MCP ajouté va aussi dans le test `TestMCP`, le README et, si ses droits changent, dans `web/src/views/AutoriserClaudeView.vue`.
- Une migration déjà publiée ne se modifie pas : en ajouter une nouvelle dans `api/internal/store/migrations`.
- Tests : voir la fin du README. `gofmt -l .` et `go vet ./...` doivent être propres.
- Les déploiements ne recopient ni `compose.yaml`, ni `deploiement/`, ni le `.env` sur le serveur : le dire clairement si un changement y touche.
- Application personnelle, un seul compte. Ne pas ajouter d'API payante sans demander.
- Le dépôt est public : aucune agence, aucun contact ni aucun texte réel dans le code, les tests ou les migrations.
- Portail, Postuler et Réseau sont ici en attendant d'avoir leur propre site : garder leurs fichiers séparés (voir « Ajouter ou déplacer une application » dans le README).
