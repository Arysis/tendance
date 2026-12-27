CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    cree_le       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    token_hash BYTEA PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX sessions_user_idx ON sessions(user_id);

-- Un sujet suivi. cle : le nom sans majuscules, accents ni espaces en trop, pour que deux
-- écritures du même nom ne fassent qu'un sujet.
CREATE TABLE sujets (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    nom         TEXT NOT NULL,
    cle         TEXT NOT NULL,
    categorie   TEXT NOT NULL DEFAULT 'autre',
    description TEXT NOT NULL DEFAULT '',
    notes       TEXT NOT NULL DEFAULT '',
    debut       DATE, -- depuis quand on en parle ; NULL : inconnu
    archive     BOOLEAN NOT NULL DEFAULT false,
    cree_le     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, cle)
);

-- Une série : le même chiffre, à la même source, relevé plusieurs fois (« Steam, joueurs en même
-- temps »). Seuls les relevés d'une même série se comparent entre eux.
CREATE TABLE series (
    id         BIGSERIAL PRIMARY KEY,
    sujet_id   BIGINT NOT NULL REFERENCES sujets(id) ON DELETE CASCADE,
    source     TEXT NOT NULL,
    source_cle TEXT NOT NULL,
    mesure     TEXT NOT NULL,
    mesure_cle TEXT NOT NULL,
    nature     TEXT NOT NULL CHECK (nature IN ('periode', 'cumul')),
    UNIQUE (sujet_id, source_cle, mesure_cle)
);

-- Un relevé par série et par jour : en renvoyer un remplace celui du jour.
CREATE TABLE releves (
    id       BIGSERIAL PRIMARY KEY,
    serie_id BIGINT NOT NULL REFERENCES series(id) ON DELETE CASCADE,
    jour     DATE NOT NULL,
    valeur   DOUBLE PRECISION NOT NULL CHECK (valeur >= 0),
    lien     TEXT NOT NULL DEFAULT '',
    cree_le  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (serie_id, jour)
);
