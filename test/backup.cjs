// Fixture-only backup operator. No external endpoint or credentials.
const assert = require('node:assert/strict')
const { createCipheriv, createHash, randomBytes } = require('node:crypto')
const { DatabaseSync } = require('node:sqlite')
const { mkdirSync, readFileSync, statSync, chownSync } = require('node:fs')
const { setTimeout: sleep } = require('node:timers/promises')
const nonce = process.env.DBACKUP_DISCOVERY
assert.match(nonce, /^[0-9a-f]{32}$/)
const file = '/data/db/lab-' + nonce + '.db'
assert.equal(process.env.DATABASE_URL, 'file:' + file)

function prepare() {
  const db = new DatabaseSync(file, {timeout: 5000})
  const source = '/backups/marker.sqlite'
  const basePath = '/backups/lab-target'
  mkdirSync(basePath, {recursive: true})
  const {uid, gid} = statSync('/data/db')
  chownSync(basePath, uid, gid)
  const marker = new DatabaseSync(source)
  marker.exec('CREATE TABLE marker(value TEXT)')
  marker.prepare('INSERT INTO marker VALUES (?)').run(nonce)
  marker.close()
  const insert = db.prepare(`INSERT INTO AdapterConfig
    (id,name,type,adapterId,config,createdAt,updatedAt) VALUES (?,?,?,?,?,?,?)`)
  insert.run('lab-source','Source','database','sqlite',
    JSON.stringify({mode:'local',path:source}),Date.now(),Date.now())
  insert.run('lab-target','Archive','storage','local-filesystem',
    JSON.stringify({basePath}),Date.now(),Date.now())
  insert.run('lab-sftp','Storage Box','storage','sftp',
    JSON.stringify({host:'box.invalid',port:23,username:'lab',pathPrefix:'/archive'}),Date.now(),Date.now())
  const primary = {host:'box.invalid',port:23,type:'ssh-ed25519',key:'synthetic',
    fingerprint:'SHA256:fixture',pinnedAt:'2026-01-02T03:04:05Z',pinnedBy:'accepted'}
  db.prepare("UPDATE AdapterConfig SET metadata=? WHERE id='lab-sftp'")
    .run(JSON.stringify({sshHostKeys:{primary}}))
  db.prepare('INSERT INTO DatabaseListCache (adapterConfigId,databasesJson,readAt,attemptedAt) VALUES (?,?,?,?)')
    .run('lab-source',JSON.stringify([{name:'marker.sqlite',tableCount:1}]),Date.now(),Date.now())
  // Seed the disposable vault using the DBackup envelope for a random key.
  const iv = randomBytes(16)
  const cipher = createCipheriv('aes-256-gcm', Buffer.from(process.env.ENCRYPTION_KEY, 'hex'), iv)
  const sealed = cipher.update(randomBytes(32).toString('hex'), 'utf8', 'hex') + cipher.final('hex')
  const envelope = [iv.toString('hex'), cipher.getAuthTag().toString('hex'), sealed].join(':')
  assert.equal(db.prepare("UPDATE EncryptionProfile SET secretKey=?, kitDownloadedAt=? WHERE name='Lab vault'").run(envelope, Date.parse("2026-01-02T03:04:05Z")).changes, 1)
  db.close()
}

async function request(path, method = 'GET') {
  const result = await fetch('http://127.0.0.1:3000/api' + path, {
    method, redirect: 'error', signal: AbortSignal.timeout(30000),
    headers: {authorization: 'Bearer ' + readFileSync('/tmp/lab-operator', 'utf8')}
  })
  assert.ok(result.ok, 'Fixture API status ' + result.status)
  return result
}

async function run(id) {
  assert.match(id, /^[a-zA-Z0-9_-]+$/)
  const result = await (await request('/jobs/' + id + '/run', 'POST')).json()
  assert.equal(result.success, true)
  assert.ok(result.executionId)
  for (let i=0; i<90; i++) {
    await sleep(1000)
    const {data} = await (await request('/jobs/' + id + '/runs')).json()
    const execution = data.runs.find(r => r.id === result.executionId)
    if (execution?.endedAt) {
      assert.equal(execution.status, 'Success')
      return
    }
  }
  throw new Error('DBackup execution timed out')
}

async function main() {
  const action = process.argv[2]
  if (action === 'prepare') return prepare()
  if (action === 'run') await run(process.argv[3])
  else assert.equal(action, 'verify')
  const files = await (await request('/storage/lab-target/files?refresh=true')).json()
  assert.equal(files.length, 1)
  assert.ok(files[0].path)
  const path = '/storage/lab-target/download?file=' + encodeURIComponent(files[0].path)
  const encrypted = Buffer.from(await (await request(path)).arrayBuffer())
  assert.ok(encrypted.length > nonce.length && !encrypted.includes(nonce))
  const plain = Buffer.from(await (await request(path + '&decrypt=true')).arrayBuffer())
  assert.ok(plain.includes(nonce), 'The backup did not contain the synthetic marker')
  process.stdout.write(createHash('sha256').update(encrypted).digest('hex'))
}
main().catch(error => { console.error(error.message); process.exitCode = 1 })
