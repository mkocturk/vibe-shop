import { remove, siteURL, start } from './compose.ts'

/** Opens the shop. What it returns runs after the tests, also when they fail. */
export default async function setup() {
  remove() // what a run that was stopped halfway left behind
  try {
    start()
    await keycloakIsReady()
  } catch (error) {
    remove()
    throw error
  }
  return remove
}

async function keycloakIsReady() {
  const deadline = Date.now() + 120_000
  while (Date.now() < deadline) {
    const answer = await fetch(`${siteURL}/auth/realms/vibe-shop`).catch(() => undefined)
    if (answer?.ok) return
    await new Promise((resolve) => setTimeout(resolve, 500))
  }
  throw new Error('Keycloak did not start in 2 minutes')
}
