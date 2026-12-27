#!/usr/bin/env bash
# Prépare un serveur Ubuntu ou Debian pour Tendance : utilisateur dédié, dossier /opt/tendance,
# .env avec des secrets au hasard, site nginx, HTTPS, clé de déploiement pour GitHub.
#
#   git clone https://github.com/Arysis/tendance /tmp/tendance
#   sudo /tmp/tendance/deploiement/installer.sh tendance.mondomaine.fr
#
# Avec --nouvelle-cle après le domaine, l'ancienne clé de déploiement est remplacée.
#
# Se relance sans risque : ce qui existe déjà (.env, clé, site nginx) est gardé. À relancer aussi
# quand compose.yaml ou deployer.sh change dans le dépôt.
set -euo pipefail

etape() { printf '\n== %s\n' "$*"; }
echec() { printf 'Erreur : %s\n' "$*" >&2; exit 1; }

DOMAINE="${1:-}"
OPTION="${2:-}"
DEPOT="$(cd "$(dirname "$(readlink -f "$0")")/.." && pwd)"
DOSSIER=/opt/tendance
UTILISATEUR=tendance
SITE=/etc/nginx/sites-available/tendance

[[ "$DOMAINE" =~ ^([a-z0-9-]+\.)+[a-z]{2,}$ ]] || echec "donne le nom de domaine, ex. : sudo $0 tendance.mondomaine.fr"
[[ -z "$OPTION" || "$OPTION" = --nouvelle-cle ]] || echec "option inconnue : $OPTION"
[ "$(id -u)" = 0 ] || echec "lance ce script avec sudo"
docker compose version > /dev/null 2>&1 || echec "Docker avec Docker Compose est nécessaire"
command -v nginx > /dev/null || echec "nginx est nécessaire sur le serveur"
command -v openssl > /dev/null || echec "openssl est nécessaire"

etape "Utilisateur et dossier"
id "$UTILISATEUR" > /dev/null 2>&1 || adduser --disabled-password --gecos "" "$UTILISATEUR"
usermod -aG docker "$UTILISATEUR"
install -d -o "$UTILISATEUR" -g "$UTILISATEUR" "$DOSSIER" "$DOSSIER/deploiement"
install -o "$UTILISATEUR" -g "$UTILISATEUR" -m 644 "$DEPOT/compose.yaml" "$DOSSIER/compose.yaml"
install -o "$UTILISATEUR" -g "$UTILISATEUR" -m 755 "$DEPOT/deploiement/deployer.sh" "$DOSSIER/deploiement/deployer.sh"

etape "Réglages ($DOSSIER/.env)"
if [ -f "$DOSSIER/.env" ]; then
  echo "Déjà présent, gardé tel quel."
else
  port=8090
  while ss -ltnH "sport = :$port" | grep -q .; do port=$((port + 1)); done
  (
    umask 077
    cat > "$DOSSIER/.env" <<FIN
POSTGRES_PASSWORD=$(openssl rand -hex 24)
CODE_INSTALLATION=$(openssl rand -hex 8)
WEB_PORT=$port
COOKIE_SECURE=true
SITE_URL=https://$DOMAINE
TENDANCE_VERSION=
FIN
  )
  chown "$UTILISATEUR:$UTILISATEUR" "$DOSSIER/.env"
  echo "Créé, avec le port $port."
fi
valeur() { grep -E "^$1=" "$DOSSIER/.env" | tail -n 1 | cut -d= -f2-; }

etape "Site nginx"
if [ -f "$SITE" ]; then
  echo "Déjà présent, gardé tel quel."
else
  cat > "$SITE" <<FIN
server {
    listen 80;
    server_name $DOMAINE;

    location / {
        proxy_pass http://127.0.0.1:$(valeur WEB_PORT);
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_buffering off;
    }
}
FIN
  ln -s "$SITE" /etc/nginx/sites-enabled/tendance
  if ! nginx -t; then
    rm -f /etc/nginx/sites-enabled/tendance "$SITE"
    echec "nginx refuse la configuration. Le site Tendance est retiré, les autres n'ont pas changé."
  fi
  nginx -s reload
fi

etape "HTTPS"
if grep -q ssl_certificate "$SITE"; then
  echo "Déjà en place."
elif ! command -v certbot > /dev/null; then
  echo "certbot est absent : installe-le (apt install certbot python3-certbot-nginx), puis relance ce script."
elif ! getent hosts "$DOMAINE" > /dev/null; then
  echo "$DOMAINE ne mène nulle part : crée son enregistrement DNS de type A vers ce serveur, puis relance ce script."
else
  certbot --nginx --redirect -d "$DOMAINE" || echo "Le certificat n'a pas été obtenu. Vérifie le DNS, puis relance ce script."
fi

etape "Clé de déploiement"
ssh_dir="/home/$UTILISATEUR/.ssh"
install -d -m 700 -o "$UTILISATEUR" -g "$UTILISATEUR" "$ssh_dir"
cle=""
if [ "$OPTION" = --nouvelle-cle ] && [ -f "$ssh_dir/authorized_keys" ]; then
  sed -i "\#$DOSSIER/deploiement/deployer.sh#d" "$ssh_dir/authorized_keys"
fi
if grep -qs "$DOSSIER/deploiement/deployer.sh" "$ssh_dir/authorized_keys"; then
  echo "Déjà autorisée. Pour en créer une autre : relance avec --nouvelle-cle après le domaine."
else
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  ssh-keygen -q -t ed25519 -N "" -C github-tendance -f "$tmp/cle"
  # Même volée, cette clé ne peut lancer que deployer.sh : ni terminal, ni accès aux fichiers.
  printf 'restrict,command="%s/deploiement/deployer.sh" %s\n' "$DOSSIER" "$(cat "$tmp/cle.pub")" >> "$ssh_dir/authorized_keys"
  chmod 600 "$ssh_dir/authorized_keys"
  chown "$UTILISATEUR:$UTILISATEUR" "$ssh_dir/authorized_keys"
  # Sur une seule ligne, sans BEGIN ni END : un collage ne peut plus la casser. Le workflow la remet en forme.
  cle="$(grep -v -- ----- "$tmp/cle" | tr -d '\n')"
fi

ip="$(ip -4 route get 1.1.1.1 2> /dev/null | sed -n 's/.* src \([0-9.]*\).*/\1/p')"
ip="${ip:-IP_DU_SERVEUR}"
cat <<FIN

== À recopier sur GitHub
Dépôt tendance, Settings, Environments, « production » (à créer s'il manque) :

Variables :
  DEPLOY_HOST = $ip
  DEPLOY_USER = $UTILISATEUR
  (DEPLOY_PORT seulement si SSH n'écoute pas sur 22)

Secrets :
  DEPLOY_KNOWN_HOSTS =
$ip $(cut -d' ' -f1,2 /etc/ssh/ssh_host_ed25519_key.pub)

  DEPLOY_SSH_KEY (une seule longue ligne, à copier en entier) =
${cle:-(déjà donnée ; pour une nouvelle, ajoute --nouvelle-cle après le domaine)}

Puis : Actions, Déployer, Run workflow.

== Pour créer ton compte sur https://$DOMAINE
Code d'installation : $(valeur CODE_INSTALLATION)
FIN
