// Forward requests over docker exec stdin/stdout to an isolated loopback API.
const readline = require('node:readline')
const base = 'http://127.0.0.1:3000'
async function ready() {
  for (let i=0;i<90;i++) {
    try {
      if ((await fetch(base+'/api/health')).ok) return
    } catch {}
    await new Promise(resolve=>setTimeout(resolve,1000))
  }
  throw new Error('DBackup startup timed out')
}
async function main() {
  await ready()
  console.log('ready')
  for await (const line of readline.createInterface({input:process.stdin})) {
    const {path,method,body,authorization} = JSON.parse(line)
    const result = await fetch(base+path,{method,headers:{authorization,'content-type':'application/json'},
      redirect:'manual',body:body||undefined,signal:AbortSignal.timeout(25000)})
    console.log(JSON.stringify([result.status,await result.text()]))
  }
}
main().catch(()=>process.exit(1))
