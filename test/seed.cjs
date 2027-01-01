// Only called by acceptance.py inside its new container. Do not log stdout.
const { DatabaseSync } = require('node:sqlite')
const { randomUUID } = require('node:crypto')
const { fixtures } = require('./probe.cjs')
const assert = require('node:assert/strict')
const nonce = process.argv[2]
assert.match(nonce,/^[a-f0-9]{32}$/)
assert.equal(process.env.DBACKUP_DISCOVERY,nonce)
const file = '/data/db/lab-'+nonce+'.db'
assert.equal(process.env.DATABASE_URL,'file:'+file)
const db = new DatabaseSync(file, {timeout: 5000})
const keys = fixtures(db,'tenant')
db.prepare('INSERT INTO User (id,name,email,emailVerified,createdAt,updatedAt) VALUES (?,?,?,?,?,?)')
  .run(randomUUID(),'New member','member@example.invalid',1,Date.now(),Date.now())
// A separate fixture operator can run a job and retrieve its backup. This
// key never leaves the container or reaches the provider.
db.prepare("UPDATE ApiKey SET permissions=? WHERE name='reader'")
  .run(JSON.stringify(['jobs:execute','jobs:read','storage:read','storage:download']))
require('node:fs').writeFileSync('/tmp/lab-operator', keys.reader, {mode:0o600})
// Simulate metadata normally created through the UI.
const now = Date.now()
db.prepare('INSERT INTO NotificationTemplate (id,name,tenantId,createdAt,updatedAt) VALUES (?,?,?,?,?)')
  .run(randomUUID(),'Lab failures','default',now,now)
db.prepare('INSERT INTO AdapterConfig (id,name,type,adapterId,config,tenantId,createdAt,updatedAt) VALUES (?,?,?,?,?,?,?,?)')
  .run('lab-alerts','Lab alerts','notification','email','{}','default',now,now)
db.prepare("INSERT INTO NotificationTemplateChannel (id,templateId,configId,events) SELECT ?,id,?,? FROM NotificationTemplate WHERE name='Lab failures'")
  .run(randomUUID(),'lab-alerts','PARTIAL|FAILED')
db.prepare('INSERT INTO EncryptionProfile (id,name,tenantId,secretKey,createdAt,updatedAt) VALUES (?,?,?,?,?,?)')
  .run(randomUUID(),'Lab vault','default','metadata-only',now,now)
db.prepare('INSERT INTO SchedulePreset (id,name,tenantId,schedule,createdAt,updatedAt) VALUES (?,?,?,?,?,?)')
  .run(randomUUID(),'Lab daily','default','0 2 * * *',now,now)
db.prepare('INSERT INTO ExcludePatternPreset (id,name,tenantId,patterns,createdAt,updatedAt) VALUES (?,?,?,?,?,?)')
  .run(randomUUID(),'Lab excludes','default','["*.tmp"]',now,now)
// The isolated lifecycle suite performs hundreds of reads during refresh.
// Give this empty test database enough quota for one run.
for (const [key, value] of [['rateLimit.api.points', '1000'], ['rateLimit.mutation.points', '200']]) {
  db.prepare('INSERT OR REPLACE INTO SystemSetting (key,value,updatedAt) VALUES (?,?,?)')
    .run(key, value, now)
}
db.close()
process.stdout.write(keys.broad)
