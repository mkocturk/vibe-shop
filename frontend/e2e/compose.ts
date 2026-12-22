import { execFileSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'

// A shop of its own, beside the one you may have open: other ports, and its own containers, images and data.
const PROJECT = 'vibe-shop-e2e'
const ports = { WEB_PORT: '43000', API_PORT: '43080', KEYCLOAK_PORT: '43081', DB_PORT: '43432' }

export const siteURL = `http://localhost:${ports.WEB_PORT}`

const run = (args: string[], stdio: 'inherit' | 'pipe') =>
  execFileSync('docker', ['compose', '-p', PROJECT, '--env-file', '.env.example', ...args], {
    cwd: fileURLToPath(new URL('../..', import.meta.url)),
    env: { ...process.env, ...ports },
    encoding: 'utf8',
    stdio: ['ignore', stdio, stdio],
    maxBuffer: 100 * 1024 * 1024,
  })

export const start = () => run(['up', '--build', '--wait'], 'inherit')

/** Deletes everything start() made, and nothing else: all of it carries the name of the project. */
export const remove = () => run(['down', '--volumes', '--rmi', 'local'], 'inherit')

export const logs = () => run(['logs', '--no-color'], 'pipe')
