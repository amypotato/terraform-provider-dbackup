const test = require('node:test')
const assert = require('node:assert/strict')
const { DatabaseSync } = require('node:sqlite')
const { fixtures, verdict, probe, objectId } = require('./probe.cjs')

test('a fresh SQLite fixture gets distinct credentials and rejects reuse', () => {
  const db = new DatabaseSync(':memory:')
  db.exec(`CREATE TABLE user(id TEXT, platformRole TEXT);
    CREATE TABLE Tenant(id TEXT);
    INSERT INTO Tenant VALUES ('default');
    CREATE TABLE ApiKey(prefix TEXT, hashedKey TEXT, permissions TEXT, tenantId TEXT, userId TEXT)`)
  const keys = fixtures(db)
  assert.notEqual(keys.reader, keys.broad)
  const rows = db.prepare('select * from ApiKey').all()
  assert.equal(rows.length,2)
  assert.equal(rows[0].prefix,keys.reader.slice(0,16))
  assert.equal(rows[0].tenantId,'default')
  assert.doesNotMatch(JSON.stringify(rows),new RegExp(keys.reader))
  assert.throws(() => fixtures(db),/Nonempty/)
  db.close()
})

test('redirects, HTML, validation failures and missing items never prove access', () => {
  for (const status of [200,302,400,404,409,422,429,500]) assert.notEqual(verdict(status,null),'accepted')
  assert.notEqual(verdict(200,{success:false}),'accepted')
  assert.equal(verdict(403,{}),'forbidden')
  assert.equal(verdict(204,null),'accepted')
  for (const id of ['default','../foo','a?b','']) assert.equal(objectId({id},'lab'),undefined)
  assert.equal(objectId({name:'other',id:'ok'},'lab'),undefined)
})

const keys = {reader:'dummy-reader',broad:'dummy-broad'}
test('stop before writes if the auth control fails', async () => {
  const methods=[]
  await assert.rejects(probe(keys,async (url,req) => {
    methods.push(req.method)
    return Response.json({}, {status:401})
  }), /Key control failed/)
  assert.ok(methods.every(m => m === 'GET'))
})

test('mocked HTTP lifecycle uses only created IDs and reports no request or response secrets',async () => {
  const deleted=[], objects=new Map()
  let counter=0
  const results=await probe(keys,async(url,r) => {
    assert.equal(new URL(url).origin,'http://127.0.0.1:3000')
    assert.equal(r.redirect,'manual')
    const p=new URL(url).pathname
    const auth=r.headers.authorization
    if (!auth && p!='/api/health') return Response.json({}, {status:401})
    if (r.method==='GET') return Response.json(objects.get(p) || [...objects.values()])
    if (auth==='Bearer '+keys.reader) return Response.json({error:'private-message'},{status:403})
    assert.equal(auth,'Bearer '+keys.broad)
    if (r.method==='POST') {
      const id='id'+(++counter)
      const obj={...JSON.parse(r.body),id}
      objects.set(p+'/'+id,obj)
      return Response.json({data:obj},{status:201})
    }
    assert.ok(objects.has(p))
    if (r.method==='DELETE') { deleted.push(p); objects.delete(p); return new Response(null,{status:204}) }
    Object.assign(objects.get(p),JSON.parse(r.body))
    return Response.json(objects.get(p))
  })
  assert.equal(objects.size,0)
  assert.ok(deleted.indexOf('/api/jobs/id5') >= 0)
  assert.ok(deleted.indexOf('/api/jobs/id5') < deleted.indexOf('/api/adapters/id4'))
  assert.ok(results.some(x => x.renameObserved))
  assert.doesNotMatch(JSON.stringify(results),/dummy|private-message|password":|Bearer /)
})
