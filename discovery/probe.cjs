// Test fixtures are valid only in the empty, network-isolated container made by run.sh.
const { randomUUID, randomBytes, scryptSync } = require('node:crypto')
const { readFileSync, existsSync } = require('node:fs')
const { networkInterfaces } = require('node:os')
const { setTimeout: sleep } = require('node:timers/promises')
const assert = require('node:assert/strict')
const origin = 'http://127.0.0.1:3000/api'

const reads = [
  '/health', '/jobs', '/users','/groups','/users/platform-people','/platform/users','/platform/groups','/platform/platform-groups', '/jobs/list', '/adapters?type=database', '/adapters?type=storage', '/adapters?type=notification', '/credentials', '/vault/credentials',
  '/tenants', '/tenants/default/members', '/tenants/default/invitations', '/sso-providers',
  '/settings/system-tasks', '/search?q=lab', '/history', '/history/runs', '/history/attention',
  '/notification-logs', '/dashboard/stats', '/dashboard/calendar', '/databases',
  '/databases/list', '/databases/servers', '/storage/explorer', '/storage/explorer/runs'
]
const readScopes = [
  'jobs:read','sources:view','destinations:read','notifications:read','credentials:read',
  'vault:read','templates:read','dashboard:read','history:read','storage:read'
]
const broadScopes = [...readScopes, 'sources:read', 'sources:write', 'destinations:write',
  'jobs:write', 'notifications:write', 'credentials:write', 'credentials:delete',
  'platform-tenants:read','platform-tenants:write','platform-accounts:read',
  'settings:read','users:read','groups:read'
]

const extraScopes = ['settings:write','api-keys:read','audit:read','platform-sharing:read','platform-sharing:write']
const profiles = {reader:readScopes, broad:[...broadScopes,...extraScopes], jobs:['jobs:read','jobs:write']}
const channelProfiles = {channels:['notifications:read','notifications:write'],templates:['templates:read','templates:write']}
function fixtures(db, suite='core') {
  // Seed the identities in the empty test database. Measured calls always use HTTP.
  const table = name => db.prepare("SELECT name FROM sqlite_master WHERE type='table' AND lower(name)=lower(?)").get(name)?.name
  const user = table('User'), keys = table('ApiKey'), tenant = table('Tenant')
  assert.ok(user && keys && tenant, 'Unexpected schema. Check the image tag.')
  for (const t of [user, keys]) {
    assert.equal(db.prepare(`SELECT count(*) AS n FROM "${t}"`).get().n, 0, 'Nonempty database')
  }
  assert.ok(db.prepare(`SELECT id FROM "${tenant}" WHERE id='default'`).get(), 'Missing home tenant')
  const insert = (t, values) => {
    const cols = db.prepare(`PRAGMA table_info("${t}")`).all().map(row => row.name)
    const fields = Object.keys(values).filter(f => cols.includes(f))
    db.prepare(`INSERT INTO "${t}" (${fields.map(f => '"'+f+'"')}) VALUES (${fields.map(() => '?')})`)
      .run(...fields.map(f => values[f]))
  }
  const userId = randomUUID()
  const dates = {createdAt: Date.now(), updatedAt: Date.now()}
  db.exec('BEGIN IMMEDIATE')
  try {
    insert(user, {id:userId, name:'Disposable lab', email:'lab@example.invalid',
      emailVerified:1, platformRole:'ADMIN', ...dates})
    const tokens = {}
    const roles = {reader:readScopes, broad:profiles.broad}
    if (suite !== 'core') {
      const delegate = randomUUID(), group = randomUUID()
      insert(user, {id:delegate, name:'Job operator', email:'operator@example.invalid', emailVerified:1, ...dates})
      insert(table('Group'), {id:group,name:'Lab jobs',tenantId:'default',permissions:JSON.stringify(profiles.jobs),...dates})
      insert(table('TenantMembership'), {tenantId:'default',groupId:group,userId:delegate,...dates})
      tokens.delegate = delegate
      tokens.group = group
      if (suite === 'tenant') {
        tokens.readGroup = randomUUID()
        insert(table('Group'), {id:tokens.readGroup,name:'Lab reader',tenantId:'default',permissions:'["jobs:read"]',...dates})
      }
      roles.jobs = profiles.jobs
    }
    if (suite === 'templates' || suite.startsWith('channels-')) Object.assign(roles,channelProfiles)
    if (suite === 'tenant') db.exec("UPDATE Tenant SET sharesWithCustomers=1 WHERE id='default'")
    for (const [name, permissions] of Object.entries(roles)) {
      const key = 'dbackup_' + randomBytes(30).toString('hex')
      // Match api-key-service.ts from the v5.1.0 release. Only random lab keys are seeded.
      const hashedKey = scryptSync(key, 'dbackup-api-key-scrypt-v1', 32).toString('hex')
      insert(keys, {id:randomUUID(), name, prefix:key.slice(0,16), hashedKey, userId:name==='jobs' ? tokens.delegate : userId,
        tenantId:'default', enabled:1, permissions:JSON.stringify(permissions), ...dates})
      tokens[name] = key
    }
    db.exec('COMMIT')
    return tokens
  } catch (e) { db.exec('ROLLBACK'); throw e }
}

function routes() {
  const file = ['.next/server/app-paths-manifest.json','/app/.next/server/app-paths-manifest.json'].find(existsSync)
  if (!file) return null
  return Object.keys(JSON.parse(readFileSync(file, 'utf8')))
    .filter(p => p.startsWith('/api/') && p.endsWith('/route')).map(p => p.slice(0,-6)).sort()
}

function verdict(status, json) {
  if (status === 401) return 'unauthenticated'
  if (status === 403) return 'forbidden'
  if (status === 404) return 'missing or out of scope'
  if (status === 405) return 'method unavailable'
  if (status === 429) return 'rate limited'
  if (status >= 200 && status < 300 && (status === 204 || (json && typeof json === 'object'))) {
    return json?.error || json?.success === false ? 'application error' : 'accepted'
  }
  return 'inconclusive'
}

function objectId(json, name) {
  const candidates = [json, json?.data, json?.tenant, json?.credential, json?.adapter, json?.job,
    json?.data?.tenant, json?.data?.credential, json?.data?.adapter, json?.data?.job]
  return candidates.find(x => x && (!x.name || x.name === name) &&
    typeof x.id === 'string' && /^[a-zA-Z0-9_-]+$/.test(x.id) && x.id !== 'default')?.id
}

async function probe(tokens, request = fetch, suite = "core", db) {
  const observations = []
  async function call(profile, method, path, body, variant) {
    const headers = {accept:'application/json'}
    if (profile !== 'anonymous') headers.authorization = 'Bearer ' + tokens[profile]
    if (body) headers['content-type'] = 'application/json'
    const res = await request(origin + path, {method, headers, body:JSON.stringify(body),
      redirect:'manual', signal:AbortSignal.timeout(15000)})
    const data = await res.json().catch(() => null)
    const result = verdict(res.status, data)
    observations.push({profile, method, path, variant, status:res.status, result})
    if (typeof data?.error === 'string' && /platform admin/i.test(data.error)) {
      observations.at(-1).reason = 'platform admin required'
      observations.at(-1).result = 'forbidden'
    }
    return result === 'accepted' ? data : null
  }
  for (const path of ['/health','/jobs']) await call('anonymous','GET',path)
  for (const profile of ['reader','broad']) {
    await call(profile,'GET','/jobs')
    assert.equal(observations.at(-1).result,'accepted', 'Key control failed. No write tests performed.')
  }
  assert.ok([401,403].includes(observations[1].status), 'Expected anonymous jobs denial')
  if (suite === 'templates') {
    await templateChecks(call,observations,db)
    return observations
  }
  if (suite.startsWith('channels-')) {
    await channelChecks(call,observations,suite)
    return observations
  }
  if (suite === 'scope') {
    await scopeChecks(call,observations)
    return observations
  }
  if (suite === 'tenant') {
    await tenantChecks(call,observations,tokens)
    return observations
  }
  for (const profile of ['reader','broad']) {
    for (const path of reads.filter(p => p !== '/jobs')) await call(profile,'GET',path)
  }

  // Only test objects returned by fresh creates. Never discover delete targets by name.
  async function lifecycle(path, variant, fields, update, child, profile='broad') {
    const name = 'lab-' + randomUUID().slice(0,8)
    const body = {name, ...fields}
    const created = await call(profile,'POST',path,body,variant)
    const id = objectId(created, name)
    if (!id) return
    const item = path + '/' + id
    if (path === '/tenants') {
      await call(profile,'GET',item,undefined,variant)
      await call(profile,'GET',item+'/members',undefined,variant)
      await call(profile,'GET',item+'/invitations',undefined,variant)
    }
    if (path === '/credentials') {
      await call(profile,'GET',item,undefined,variant)
      await call(profile,'GET',item+'/usage',undefined,variant)
    }
    if (update) {
      const renamed = name + '-edit'
      await call(profile,update,item,update === 'PATCH' ? {name:renamed} : {...body, name:renamed},variant)
      const readPath = path === '/adapters' ? path+'?type='+fields.type : path === '/jobs' ? path : item
      const value = await call(profile,'GET',readPath,undefined,variant)
      const rows = [value,value?.data,value?.adapters,value?.data?.adapters,value?.credential,value?.tenant,value?.jobs,value?.data?.jobs,value?.data?.credential,value?.data?.tenant].flat()
      observations.at(-1).renameObserved = rows.some(x => x?.id === id && x?.name === renamed)
    }
    if (child) await child(id)
    await call(profile,'DELETE',item,undefined,variant)
    if (['/adapters','/jobs'].includes(path)) {
      const after = await call(profile,'GET',path === '/adapters' ? path+'?type='+fields.type : path,undefined,variant)
      if (Array.isArray(after)) observations.at(-1).stillListed = after.some(x => x?.id === id)
    } else await call(profile,'GET',item,undefined,variant)
  }

  await lifecycle('/tenants','reader control',{},null,null,'reader')
  await lifecycle('/tenants','tenant',{},'PATCH')
  await lifecycle('/credentials','password profile',{type:'USERNAME_PASSWORD',
    data:{username:'lab',password:randomBytes(18).toString('hex')}},'PUT')
  let triedStorage = false
  const withSource = async sourceId => {
    triedStorage = true
    await lifecycle('/adapters','S3',storage, 'PUT', async destinationId => {
      if (!sourceId) return
      await lifecycle('/jobs','paused database job',{sourceId,
        destinations:[{configId:destinationId,priority:0}], schedule:'0 2 29 2 *',
        enabled:false, databases:['lab']},'PUT')
    })
  }
  await lifecycle('/adapters','mysql',source,'PUT',withSource)
  if (!triedStorage) await withSource()
  await lifecycle('/adapters','webhook',{type:'notification',adapterId:'generic-webhook',
    config:{webhookUrl:'https://notify.invalid/lab'}},'PUT')
  await lifecycle('/adapters','local filesystem',{type:'storage',adapterId:'local-filesystem',
    config:{basePath:'/tmp/lab'}},null)
  return observations
}

const source = {type:'database',adapterId:'mysql',config:{host:'mysql.invalid',port:3306,user:'lab',password:'dummy'}}
const storage = {type:'storage',adapterId:'s3-generic',config:{bucket:'lab',region:'us-east-1',
  endpoint:'https://storage.invalid',accessKeyId:'dummy',secretAccessKey:'dummy'}}
async function create(call, path, name, fields, profile='broad') {
  const data = await call(profile,'POST',path,{name,...fields},name)
  return objectId(data,name)
}

async function scopeChecks(call, log) {
  for (const profile of ['jobs','reader','broad']) {
    for (const path of ['/templates','/vault/keys','/api-keys','/audit','/audit/timeline?start=2026-12-01&end=2026-12-31',
      '/system/timezone','/jobs/schedules','/jobs/timeline','/adapters?type=database',
      '/adapters?type=storage','/adapters?type=notification','/settings/system-tasks',
      '/settings/database/download','/system/filesystem','/tenants','/jobs']) {
      await call(profile,'GET',path)
    }
  }
  for (const taskId of ['system.check_for_updates','system.config_backup']) {
    await call('broad','POST','/settings/system-tasks',{taskId,enabled:false},taskId)
  }
  for (const f of [
    {type:'storage',adapterId:'local-filesystem',config:{basePath:'/tmp/lab'}},
    {type:'database',adapterId:'sqlite',config:{mode:'local',path:'/tmp/lab.sqlite'}},
    {type:'storage',adapterId:'docker-volume',storageRole:'SOURCE',config:{connectionMode:'direct'}},
    {...source,config:{...source.config,options:'--verbose'}}
  ]) await create(call,'/adapters',f.adapterId+' restricted',f)
  const sourceId = await create(call,'/adapters','orders',source)
  const first = await create(call,'/adapters','primary',storage)
  const second = await create(call,'/adapters','secondary',{...storage,config:{...storage.config,bucket:'lab2'}})
  const templates = await call('reader','GET','/templates')
  const policy = templates?.data?.retention?.[0]?.id
  if (!(sourceId && first && second)) return
  const fields = {sourceId,enabled:false,schedule:'0 2 * * *',databases:['orders'],
    destinations:[{configId:first,priority:0,retentionPolicyId:policy},{configId:second,priority:1}]}
  await create(call,'/jobs','denied control',fields,'reader')
  const job = await create(call,'/jobs','minimal',fields,'jobs')
  if (!job) return
  const path = '/jobs/'+job
  await call('jobs','PUT',path,{schedule:'0 3 * * *'},'schedule only')
  const rows = await call('jobs','GET','/jobs')
  const saved = rows?.find(r => r.id === job)
  if (saved) {
    log.at(-1).checks = {
      scheduleChanged:saved.schedule === '0 3 * * *', stillPaused:saved.enabled === false,
      sameSource:saved.sourceId === sourceId,
      selection:JSON.stringify(saved.databases) === '["orders"]' || saved.databases === '["orders"]',
      ordered:saved.destinations?.[0]?.configId === first && saved.destinations?.[1]?.configId === second,
      linkedPolicy:!!policy && saved.destinations?.[0]?.retentionPolicyId === policy
    }
    log.at(-1).jobFields = Object.keys(saved)
    log.at(-1).destinationFields = Object.keys(saved.destinations?.[0] || {})
  }
  const filtered = await call('jobs','GET','/jobs/list?id='+job)
  log.at(-1).matched = filtered?.data?.rows?.some(r => r.id === job) ?? false
  await call('jobs','GET',path+'/runs')
  await call('jobs','POST',path+'/clone',{name:'paused copy'})
  await call('jobs','DELETE',path)
  const after = await call('jobs','GET','/jobs')
  log.at(-1).stillListed = after?.some(r => r.id === job)
}

async function tenantChecks(call, log, tokens) {
  const tenant = await create(call,'/tenants','Customer',{})
  if (!tenant) return
  const base = '/tenants/default'
  const members = base+'/members', invitations=base+'/invitations'
  const invitation = await call('broad','POST',invitations,{groupId:tokens.group,days:1})
  const linkId = objectId(invitation)
  if (linkId) {
    await call('broad','GET',invitations)
    await call('broad','DELETE',invitations+'/'+linkId)
  }
  await call('broad','GET',members)
  const member = members+'/'+tokens.delegate
  await call('broad','PATCH',member,{groupId:tokens.readGroup},'reduce operator permissions')
  await call('jobs','GET','/jobs',undefined,'after group change')
  await call('broad','DELETE',member,undefined,'remove operator membership')
  await call('jobs','GET','/jobs',undefined,'after losing membership')
  await call('broad','POST',members,{userId:tokens.delegate,groupId:tokens.group},'restore operator membership')
  await call('jobs','GET','/jobs',undefined,'after regaining membership')
  await call('broad','GET','/users/'+tokens.delegate)
  await call('broad','GET','/groups/'+tokens.group)
  const id = await create(call,'/adapters','lab-notify',{type:'notification',adapterId:'generic-webhook',
    config:{webhookUrl:'https://notify.invalid/lab'}})
  if (!id) return
  const path = '/adapters/'+id
  await call('broad','GET',path+'/details')
  await call('reader','GET',path+'/share')
  await call('broad','GET',path+'/share')
  await call('broad','PUT',path+'/share',{tenantIds:[tenant],allTenants:false},'share')
  const value = await call('broad','GET',path+'/share')
  log.at(-1).customerReferenced = JSON.stringify(value).includes(tenant)
  await call('broad','PUT',path+'/share',{tenantIds:[],allTenants:false,confirmed:true},'unshare')
  const mysql = await create(call,'/adapters','lab-db',source)
  if (mysql) {
    const rules = '/adapters/'+mysql+'/database-assignments/rules'
    const rule = await call('broad','POST',rules,{pattern:'lab_*',tenantId:tenant})
    const ruleId = objectId(rule)
    if (ruleId) await call('broad','DELETE',rules+'/'+ruleId)
    for (const part of ['details','health-history','version-history','database-assignments/rules']) {
      await call('broad','GET','/adapters/'+mysql+'/'+part)
    }
  }
}

const webhook = {webhookUrl:'https://notify.invalid/lab'}
const channels = {
  discord:webhook, slack:webhook, teams:webhook, 'generic-webhook':webhook,
  gotify:{serverUrl:'https://notify.invalid',appToken:'dummy'},
  ntfy:{serverUrl:'https://notify.invalid',topic:'lab'},
  pushover:{appToken:'dummy',userKey:'dummy'},
  telegram:{botToken:'dummy',chatId:'12345'},
  'twilio-sms':{accountSid:'dummy',authToken:'dummy',from:'+15550100000',to:'+15550100001'},
  email:{host:'smtp.invalid',from:'lab@example.invalid',to:'test@example.invalid'}
}
async function channelChecks(call,log,suite) {
  const cases = Object.entries(channels)
  const list = '/adapters?type=notification'
  for (const [adapterId,config] of suite === 'channels-a' ? cases.slice(0,5) : cases.slice(5)) {
    const id = await create(call,'/adapters',adapterId,{type:'notification',adapterId,config},'channels')
    if (!id) continue
    const item = '/adapters/'+id
    const name = adapterId+' edited'
    await call('channels','PUT',item,{name},adapterId)
    const rows = await call('channels','GET',list,undefined,adapterId)
    log.at(-1).renameObserved = rows?.some(r => r.id === id && r.name === name && r.adapterId === adapterId) ?? false
    await call('channels','DELETE',item,undefined,adapterId)
    const after = await call('channels','GET',list,undefined,adapterId)
    log.at(-1).stillListed = after?.some(r => r.id === id)
  }
}

async function templateChecks(call,log,db) {
  const direct = await create(call,'/adapters','Direct',{type:'notification',adapterId:'generic-webhook',config:webhook},'channels')
  const viaTemplate = await create(call,'/adapters','From template',{type:'notification',adapterId:'slack',config:webhook},'channels')
  assert.ok(direct && viaTemplate)
  // Model an existing UI-created notification template. This is setup, not an API write.
  const template = randomUUID()
  db.prepare('INSERT INTO NotificationTemplate (id,name,tenantId,createdAt,updatedAt) VALUES (?,?,?,?,?)')
    .run(template,'Lab failures','default',Date.now(),Date.now())
  db.prepare('INSERT INTO NotificationTemplateChannel (id,templateId,configId,events) VALUES (?,?,?,?)')
    .run(randomUUID(),template,viaTemplate,'FAILED')
  await call('channels','GET','/templates')
  await call('templates','GET','/adapters?type=notification')
  const data = (await call('templates','GET','/templates'))?.data
  assert.ok(data)
  log.at(-1).counts = Object.fromEntries(['retention','naming','schedules','notifications','excludes','channels'].map(k=>[k,data[k].length]))
  log.at(-1).checks = {
    templateChannel:data.notifications.some(n=>n.id===template && n.channels.some(c=>c.configId===viaTemplate && c.events==='FAILED')),
    channelSummary:data.channels.some(c=>c.id===direct)
  }
  const folder = await create(call,'/adapters','Folder',{type:'storage',adapterId:'sftp',storageRole:'SOURCE',
    config:{host:'sftp.invalid',username:'lab',password:'dummy'}})
  const dest = await create(call,'/adapters','Bucket',storage)
  const naming = data.naming[0]?.id, preset = data.schedules[0], retention = data.retention[0]?.id, exclude = data.excludes[0]?.id
  assert.ok(folder && dest && naming && preset && retention && exclude)
  const job = await create(call,'/jobs','Folder job',{
    enabled:false,schedule:preset.schedule,namingTemplateId:naming,schedulePresetId:preset.id,
    sources:[{configId:folder,path:'exports',excludePatternPresetIds:[exclude]}],
    destinations:[{configId:dest,retentionPolicyId:retention}],
    notificationIds:[direct],notificationTemplateIds:[template],notificationEvents:'FAILED'
  },'jobs')
  if (!job) return
  async function check(variant,attached) {
    const rows = await call('jobs','GET','/jobs',undefined,variant)
    const row = rows?.find(r=>r.id===job)
    if (!row) return
    log.at(-1).checks = {
      paused:row.enabled===false,
      schedule:row.schedulePresetId===preset.id,
      naming:row.namingTemplateId===naming,
      retention:row.destinations[0]?.retentionPolicyId===retention,
      exclude:row.sources[0]?.excludePatternPresetIds?.includes(exclude)??false,
      channel:attached ? row.notifications.some(c=>c.id===direct) : row.notifications.length===0,
      template:attached ? row.notificationTemplates.some(t=>t.templateId===template) : row.notificationTemplates.length===0,
      events:row.notificationEvents==='FAILED'
    }
  }
  await check('created',true)
  await call('jobs','PUT','/jobs/'+job,{name:'Edited folder job'},'rename only')
  await check('after rename',true)
  await call('jobs','PUT','/jobs/'+job,{notificationIds:[],notificationTemplateIds:[]},'clear both')
  await check('after clearing',false)
}

async function main() {
  const [nonce, image, digest, suite] = process.argv.slice(2)
  assert.ok(/^[a-f0-9]{32}$/.test(nonce) && process.env.DBACKUP_DISCOVERY === nonce)
  assert.ok(Object.values(networkInterfaces()).flat().every(a => a.internal))
  const file = '/data/db/lab-' + nonce + '.db'
  assert.equal(process.env.DATABASE_URL, 'file:' + file)
  assert.ok(existsSync('/.dockerenv'))
  let healthy = false
  for (let i=0; i<120; i++) {
    const ready = await fetch(origin+'/health',{redirect:'manual',signal:AbortSignal.timeout(2000)})
      .then(r => r.ok).catch(() => false)
    if (ready && existsSync(file)) { healthy = true; break }
    await sleep(1000)
  }
  assert.ok(healthy, 'Health or disposable database readiness failed')
  const { DatabaseSync } = require('node:sqlite')
  const db = new DatabaseSync(file)
  const inventory = routes()
  let observations
  try { observations = await probe(fixtures(db,suite),fetch,suite,db) } finally { db.close() }
  const grants = suite === 'templates' || suite.startsWith('channels-') ? {...profiles,...channelProfiles} : profiles
  console.log(JSON.stringify({image,digest,at:new Date().toISOString(),suite,profiles:suite==='core'?{reader:readScopes,broad:profiles.broad}:grants,
    inventory:suite==='core'?inventory:undefined,observations},null,2))
}

module.exports = { probe, fixtures, verdict, objectId }
if (require.main === module || process.argv[1] === '-') {
  main().catch(e => { console.error(e.code || 'Probe failed',e.name === 'AssertionError' ? e.message : 'Check fixture compatibility and readiness'); process.exitCode = 1 })
}
