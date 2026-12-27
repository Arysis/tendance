# Tendance

Application web personnelle (PWA) qui suit la popularité de sujets et montre ce qui monte, sur un mois au plus. Claude envoie les chiffres par un connecteur MCP ; l'app les garde, trace les courbes et fait les classements.

## Ce que fait l'app

- **Classement** : les plus fortes hausses du mois, les nouveaux sujets et les plus populaires.
- **Sujets** : tous les sujets suivis, avec recherche et archives.
- **Page d'un sujet** : une courbe par chiffre suivi, tous les relevés avec leur source, des notes. Donner à un sujet le nom d'un autre propose de les fusionner.
- **Ajouter** : saisir un relevé à la main.
- **Réglages** : connecter Claude, changer de mot de passe.
- **Hors ligne** : les dernières données lues restent visibles.

## Comment la hausse est calculée

- Un **relevé** est un chiffre lu à une date. On ne compare que le même chiffre à la même source.
- Le dernier relevé est comparé au plus ancien des 31 jours précédents.
- Pour un **total** (vues totales), qui monte toujours, on compare le gain par jour. Il faut donc trois relevés.
- Des mesures différentes ne se mélangent pas : il y a un classement de popularité par mesure.

| Statut | Règle |
| --- | --- |
| Nouveau | On en parle depuis moins de 7 jours |
| Repart | +30 % ou plus, pour un sujet de plus d'un mois ou qui avait baissé |
| En hausse | +10 % ou plus |
| Stable | Entre -10 % et +10 % |
| En baisse | -10 % ou moins |
| À suivre | Pas encore de quoi comparer |
| Sans relevé récent | Aucun relevé depuis un mois |

Le calcul est dans `api/internal/stats`.

## Lancer en local

Il faut Docker avec Docker Compose.

```sh
cp .env.example .env
docker compose up --build
```

L'app est sur http://localhost:8090. Le code d'installation demandé est `CODE_INSTALLATION` dans `.env`.

Pour le front avec rechargement à chaud : garde la pile lancée, puis `cd web && npm install && npm run dev`.

## Mettre en ligne (VPS avec Docker et nginx)

### Une seule fois

1. **DNS** : crée un enregistrement de type A, par exemple `tendance.mondomaine.fr`, vers l'adresse IP du VPS.
2. **Sur le VPS** :

   ```sh
   git clone https://github.com/Arysis/tendance /tmp/tendance
   sudo /tmp/tendance/deploiement/installer.sh tendance.mondomaine.fr
   ```

   Le script crée l'utilisateur `tendance`, le dossier `/opt/tendance`, un `.env` avec des secrets au hasard, le site nginx, le certificat HTTPS (avec certbot) et la clé de déploiement. Il ne touche pas aux autres sites. Il choisit un port libre à partir de 8090.
3. **Sur GitHub** : Settings › Environments › `production`. Recopie les variables et les secrets affichés à la fin du script. Coche « Required reviewers » et ajoute-toi, pour valider chaque mise en ligne.
4. **Premier déploiement** : Actions › Déployer › Run workflow.
5. **Ton compte** : ouvre le site et crée-le avec le code d'installation affiché par le script. L'app n'accepte qu'un seul compte.

### Ensuite

Chaque arrivée de code sur `main` lance les tests, publie les images sur ghcr.io, puis met le serveur à jour. Le serveur sauvegarde la base avant (10 sauvegardes gardées dans `/opt/tendance/sauvegardes`) et revient à la version précédente si la nouvelle ne répond pas.

- **Revenir en arrière** : Actions › Déployer › Run workflow, avec une version déjà publiée (ex. `sha-1a2b3c4`).
- **`compose.yaml` ou `deployer.sh` ont changé** : refais l'étape 2 avec un dépôt à jour. Le `.env` et la clé sont gardés.
- **Clé de déploiement perdue ou refusée** : `sudo /tmp/tendance/deploiement/installer.sh tendance.mondomaine.fr --nouvelle-cle`, puis remplace le secret `DEPLOY_SSH_KEY` sur GitHub.
- **Mot de passe perdu** : `cd /opt/tendance && sudo docker compose exec api server mot-de-passe TON-EMAIL`.
- **Restaurer une sauvegarde**, sur une base vide : `gunzip -c sauvegardes/FICHIER.sql.gz | sudo docker compose exec -T db psql -U tendance tendance`.

## Connecteur Claude (MCP)

Dans l'app, Réglages › Claude donne l'adresse à ajouter dans Claude (Paramètres › Connecteurs › Ajouter un connecteur personnalisé).

| Outil | Rôle |
| --- | --- |
| `lister_sujets` | Sujets suivis et noms exacts des chiffres à relever |
| `ajouter_releves` | Enregistrer jusqu'à 100 chiffres, chacun avec son lien |
| `classement` | Hausses, nouveaux et populaires |
| `lire_sujet` | Tout l'historique d'un sujet |
| `modifier_sujet` | Nom, catégorie, notes, archivage |
| `supprimer_releve` | Retirer un relevé faux |

L'accès passe par OAuth 2.1 avec PKCE. Seules les adresses de retour de claude.ai et claude.com sont acceptées.

## Organisation

| Dossier | Contenu |
| --- | --- |
| `api/` | API Go et serveur MCP |
| `web/` | PWA Vue 3 et Vite, servie par nginx |
| `deploiement/` | Installation et mise à jour du serveur |
| `compose.yaml` | Les trois services : `web`, `api`, `db` (PostgreSQL 16) |
| `DESIGN.md` | Règles d'interface |

## Tests

```sh
docker run -d --rm --name pg-test -e POSTGRES_PASSWORD=test -p 127.0.0.1:55432:5432 postgres:16-alpine
cd api && TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:55432/postgres?sslmode=disable' go test ./...
cd ../web && npm run build
```

Sans `TEST_DATABASE_URL`, les tests qui ont besoin de PostgreSQL sont ignorés.
