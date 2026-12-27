// Petit client de l'API : cookie de session, JSON, erreurs lisibles.
export class ApiError extends Error {
  constructor(status, message, sujetId) {
    super(message)
    this.status = status
    this.sujetId = sujetId // nom déjà pris : le sujet avec lequel fusionner
  }
}

let surDeconnexion = () => {}
export const quandDeconnecte = (f) => { surDeconnexion = f }

async function request(method, path, body) {
  const headers = { 'X-Requested-With': 'tendance' }
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  let res
  try {
    res = await fetch(`/api${path}`, {
      method,
      headers,
      credentials: 'same-origin',
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, 'Pas de connexion. Réessaie quand le réseau revient.')
  }
  if (res.status === 204) return null
  const data = await res.json().catch(() => null)
  if (!res.ok) {
    if (res.status === 401 && !path.startsWith('/auth/') && path !== '/me') surDeconnexion()
    throw new ApiError(res.status, data?.erreur || `Erreur ${res.status}`, data?.sujet_id)
  }
  return data
}

export const api = {
  get: (p) => request('GET', p),
  post: (p, b) => request('POST', p, b ?? {}),
  put: (p, b) => request('PUT', p, b),
  del: (p) => request('DELETE', p),
}
