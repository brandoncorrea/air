import { useEffect, useState } from 'react'

import './ApiStatus.css'

const timeoutMs = 5000
const recheckMs = 30_000

interface Status {
  state: 'checking' | 'up' | 'unreachable' | 'unconfigured'
  text: string
}

const checking: Status = { state: 'checking', text: 'air-api: checking…' }
const unreachable: Status = { state: 'unreachable', text: 'air-api unreachable' }
const unconfigured: Status = { state: 'unconfigured', text: 'air-api not configured' }

export function ApiStatus() {
  const base = import.meta.env.VITE_AIR_API
  const [status, setStatus] = useState(base ? checking : unconfigured)

  useEffect(() => (base ? watchAir(base, setStatus) : undefined), [base])

  return (
    <p className="api-status" role="status" data-state={status.state}>
      {status.text}
    </p>
  )
}

// Reports what air-api says, now and 30 s after each check ends, until the returned
// function is called.
function watchAir(base: string, report: (status: Status) => void): () => void {
  let closed = false
  let nextCheck: ReturnType<typeof setTimeout>
  // Each check starts the next once it ends, so two never overlap.
  async function check() {
    let status: Status
    try {
      status = await askAir(base)
    } catch {
      status = unreachable
    }
    if (!closed) {
      report(status)
      nextCheck = setTimeout(check, recheckMs)
    }
  }

  void check()

  return () => {
    closed = true
    clearTimeout(nextCheck)
  }
}

async function askAir(base: string): Promise<Status> {
  const [health, version] = await Promise.all([
    getJSON(`${base}/health`),
    getJSON(`${base}/version`),
  ])
  if (health.status !== 'up' || typeof version.commit !== 'string' || !version.commit) {
    throw new Error('air-api did not say it is up, and which version it is')
  }

  return { state: 'up', text: `air-api up, version ${version.commit}` }
}

async function getJSON(url: string) {
  const abort = new AbortController()
  // Not AbortSignal.timeout, which a test's fake clock can't run. Aborting an answered
  // call does nothing, so the timer is left to run out.
  setTimeout(() => abort.abort(), timeoutMs)
  const response = await fetch(url, { cache: 'no-store', signal: abort.signal })
  if (!response.ok) {
    throw new Error(`${url} answered ${response.status}`)
  }

  return response.json()
}
