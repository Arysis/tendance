-- Portail : l'ordre des carrés choisi par la personne (codes de web/src/applications.js).
CREATE TABLE portail (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    ordre   TEXT[] NOT NULL
);

-- Postuler : une agence ou une mission repérée. cle : même rôle que dans sujets.
CREATE TABLE pistes (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    nom        TEXT NOT NULL,
    cle        TEXT NOT NULL,
    type       TEXT NOT NULL,
    ville      TEXT NOT NULL DEFAULT '',
    note       DOUBLE PRECISION CHECK (note BETWEEN 0 AND 10), -- NULL : pas notée
    statut     TEXT NOT NULL,
    statut_le  DATE NOT NULL, -- depuis quand elle a ce statut : sert aux relances
    contact    TEXT NOT NULL DEFAULT '',
    source     TEXT NOT NULL DEFAULT '',
    raison     TEXT NOT NULL DEFAULT '',
    message    TEXT NOT NULL DEFAULT '', -- brouillon à envoyer
    trouvee_le DATE NOT NULL,
    UNIQUE (user_id, cle)
);

-- Réseau : un texte à publier. Plusieurs textes le même jour : au choix.
CREATE TABLE posts (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sujet      TEXT NOT NULL,
    cle        TEXT NOT NULL,
    type       TEXT NOT NULL,
    texte      TEXT NOT NULL,
    image      TEXT NOT NULL DEFAULT '', -- idée d'image
    source     TEXT NOT NULL DEFAULT '',
    remarque   TEXT NOT NULL DEFAULT '', -- ce qu'il faut vérifier ou savoir avant de publier
    jour       DATE, -- jour de publication conseillé ; NULL : pas de date
    statut     TEXT NOT NULL,
    propose_le DATE NOT NULL,
    publie_le  DATE,
    UNIQUE (user_id, cle)
);
