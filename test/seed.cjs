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
const db = new DatabaseSync(file)
const keys = fixtures(db,'tenant')
db.prepare('INSERT INTO User (id,name,email,emailVerified,createdAt,updatedAt) VALUES (?,?,?,?,?,?)')
  .run(randomUUID(),'New member','member@example.invalid',1,Date.now(),Date.now())
// Simulate metadata normally created through the UI. No actual key material
// or delivery configuration is needed because every job stays paused.
const now = Date.now()
db.prepare('INSERT INTO NotificationTemplate (id,name,tenantId,createdAt,updatedAt) VALUES (?,?,?,?,?)')
  .run(randomUUID(),'Lab failures','default',now,now)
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
