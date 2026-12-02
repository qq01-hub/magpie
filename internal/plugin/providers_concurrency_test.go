package plugin

import (
	"bytes"
	"context"
	"os/exec"
	"testing"
	"time"
)

// The fixture holds a handful of account reads at explicit gates. No vendor,
// CLI process or large allocation is needed to check the listing's scheduling.
func TestProviderListingBoundsAccountReads(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node on PATH")
	}
	for _, name := range []string{"bounded", "failure", "cancelled", "quiet", "unsigned"} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			cmd := exec.CommandContext(ctx, node, "-e", providerListingConcurrencyJS, name)
			cmd.Stdin = bytes.NewReader(hostJS)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("account model listing: %v\n%s", err, out)
			}
		})
	}
}

const providerListingConcurrencyJS = `
const assert = require('node:assert/strict')
const vm = require('node:vm')
const { AsyncLocalStorage } = require('node:async_hooks')
const source = require('node:fs').readFileSync(0, 'utf8')
const start = source.indexOf('// providers lists each provider')
const end = source.indexOf('// rowOf is', start)
assert.ok(start >= 0 && end > start, 'production providers section exists')
const name = process.argv[1]
const keys = name === 'unsigned' ? [] : ['a', 'b', 'c', 'd', 'e', 'f']
const quiet = name === 'quiet'
const controller = new AbortController()
const proxy = new AsyncLocalStorage()
const starts = [], held = new Map(), kept = new Map()
let active = 0, peak = 0, fastFinished = false
const stored = Object.fromEntries(keys.map(key => [key, { type: 'oauth' }]))
const context = vm.createContext({
  readAuth: () => stored,
  auths: () => new Map([['slow', {}], ['fast', {}]]),
  accountsOf: (_, id) => id === 'slow' ? keys : ['fast-key'],
  infoGen: 7, listWait: 20000,
  via: proxy,
  info: async (id, key, strict, limit, off, signal) => {
    if (id === 'fast') {
      fastFinished = true
      return { models: { fast: { id: 'fast' } } }
    }
    if (off) return { models: {}, fellBack: true }
    const account = key ?? keys[0] ?? id
    assert.equal(strict, key !== undefined, 'secondary accounts keep strict reads')
    assert.equal(limit, 20000, 'each account keeps its hook budget')
    assert.equal(signal, controller.signal, 'active reads receive caller cancellation')
    assert.equal(proxy.getStore(), 'proxy-' + (key ?? keys[0] ?? ''), 'account proxy survives queuing')
    starts.push(account)
    active++
    peak = Math.max(peak, active)
    try {
      await new Promise((resolve, reject) => held.set(account, { resolve, reject }))
      return { models: { [account]: { id: account } } }
    } finally {
      active--
    }
  },
  keepInfo: (key, value, gen) => {
    assert.equal(gen, 7)
    kept.set(key, value)
  },
  rowOf: (id, a, keys, stored, p, own) => ({ id, keys, p, own }),
})
vm.runInContext(source.slice(start, end), context)
const tick = () => new Promise(resolve => setImmediate(resolve))
const release = key => held.get(key)?.resolve()
async function main() {
  const proxies = { slow: Object.fromEntries(['', ...keys].map(key => [key, 'proxy-' + key])) }
  const listing = context.providers({ proxies, off: quiet ? ['slow'] : [] }, controller.signal)
  // Observe rejection immediately, before advancing the gates.
  const settled = listing.then(value => ({ value }), error => ({ error }))
  await tick()
  assert.ok(fastFinished, 'another provider lists while slow accounts are held')
  if (quiet) {
    const { value, error } = await settled
    assert.ifError(error)
    assert.equal(starts.length, 0, 'switched-off provider asks no models hook')
    assert.equal(value[0].p.fellBack, true)
    return
  }
  if (name === 'unsigned') {
    assert.deepEqual(starts, ['slow'], 'unsigned provider still gets one discovery read')
    release('slow')
    assert.ifError((await settled).error)
    return
  }
  if (name === 'cancelled') {
    controller.abort()
    const running = [...starts]
    for (const key of running) release(key)
    const { error } = await settled
    assert.equal(error?.name, 'AbortError', 'caller cancellation stops the queued listing')
    assert.deepEqual(starts, running, 'cancelled queue starts no further account hooks')
    assert.equal(active, 0, 'active fixture reads have settled')
    return
  }
  assert.equal(peak, 4, 'at most four account model reads start together, including the first')
  assert.deepEqual(starts, ['a', 'b', 'c', 'd'], 'remaining account reads are lazy')
  if (name === 'failure') held.get('b').reject(new Error('account refused'))
  else release('b')
  await tick()
  assert.deepEqual(starts, ['a', 'b', 'c', 'd', 'e'], 'a completed read frees one slot')
  release('e')
  await tick()
  assert.deepEqual(starts, ['a', 'b', 'c', 'd', 'e', 'f'], 'queued reads make progress')
  for (const key of ['f', 'd', 'c', 'a']) release(key)
  const { value, error } = await settled
  assert.ifError(error)
  const row = value.find(row => row.id === 'slow')
  assert.deepEqual(Array.from(row.keys), keys, 'account order is retained')
  assert.deepEqual(Object.keys(row.p.models), ['a'], 'first account stays the provider default')
  for (let i = 1; i < keys.length; i++) {
    const key = keys[i], own = row.own[i - 1]
    if (name === 'failure' && key === 'b') {
      assert.equal(own.failed, true)
      assert.equal(own.listError, 'account refused')
      assert.equal(kept.has(key), false, 'a failed read is not cached')
    } else {
      assert.deepEqual(Object.keys(own.models), [key], 'result belongs to the original account')
      assert.equal(kept.get(key), own, 'successful account info is cached')
    }
  }
  assert.equal(kept.get('a'), row.p, 'first account info is cached too')
  assert.equal(active, 0)
  assert.equal(peak, 4)
}
main().catch(error => { console.error(error); process.exitCode = 1 })
`
