// Simulate an operator editing the disposable key outside Terraform.
const assert = require('node:assert/strict')
const { DatabaseSync } = require('node:sqlite')
const nonce = process.env.DBACKUP_DISCOVERY
assert.match(nonce, /^[0-9a-f]{32}$/)
const file = '/data/db/lab-' + nonce + '.db'
assert.equal(process.env.DATABASE_URL, 'file:' + file)
// The running app can still be writing after the preceding CLI refresh.
const db = new DatabaseSync(file, {timeout: 5000})
const key = db.prepare("SELECT id, permissions FROM ApiKey WHERE name='broad'").get()
const grants = new Set(JSON.parse(key.permissions))
const action = process.argv[2]
assert.ok(['remove-read', 'disable', 'restore'].includes(action))
if (action === 'remove-read') assert.ok(grants.delete('jobs:read'))
if (action === 'restore') grants.add('jobs:read')
const result = db.prepare('UPDATE ApiKey SET permissions=?, enabled=? WHERE id=?')
  .run(JSON.stringify([...grants]), action === 'disable' ? 0 : 1, key.id)
assert.equal(result.changes, 1)
db.close()
