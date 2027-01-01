"""Reconcile lab evidence, the Next.js manifest, v5.1.0 route handlers and Scalar spec."""
import json
import re
import sys
from pathlib import Path
from collections import defaultdict

here = Path(__file__).parent
root = Path(sys.argv[1])
api = root / 'src/app/api'
schema = (Path(sys.argv[2]) if len(sys.argv)>2 else root / 'api-docs/openapi.yaml').read_text()
runs = [json.loads((here / 'results' / (s+'.json')).read_text()) for s in ('core','scope','tenant','templates','channels-a','channels-b')]
assert len({r['digest'] for r in runs}) == 1
manifest = set(runs[0]['inventory'])
sources = {'/api/'+p.parent.relative_to(api).as_posix():p for p in api.rglob('route.ts')}
assert manifest == set(sources), manifest.symmetric_difference(sources)
methods = {(p,m) for p,f in sources.items() for m in re.findall(
    r'^export (?:async function|const) (GET|POST|PUT|PATCH|DELETE)\b',f.read_text(),re.M)}
assert {p for p,m in methods} == manifest
# The pinned YAML uses two-space path keys and four-space method keys.
spec = set()
for line in schema.splitlines():
    if line.startswith('  /'):
        path = '/api'+line.strip().rstrip(':').replace('{','[').replace('}',']')
    if re.match(r'^    (get|post|patch|put|delete):$',line):
        spec.add((path,line.strip()[:-1].upper()))
assert len(spec) == 105 and spec <= methods, spec - methods
seen = defaultdict(lambda:defaultdict(set))
allowed = set()
count = 0
for run in runs:
    for row in run['observations']:
        if row['profile']=='anonymous':
            continue
        path = '/api'+row['path'].split('?')[0]
        matches = [p for p in manifest if re.fullmatch(re.sub(r'\[[^]]+\]','[^/]+',p),path)]
        route = min(matches,key=lambda p:p.count('['))
        key = (route,row['method'])
        assert key in methods
        seen[key][row['profile']].add(row['status'])
        if row['result']=='accepted':
            allowed.add(key)
        count += 1
lines = ['# DBackup v5.1.0 HTTP coverage','',
    f'{count} bearer requests covered {len(seen)} of {len(methods)} method/path pairs across {len(manifest)} route patterns. '
    f'{len(allowed)} pairs returned success for at least one key. {len(allowed-spec)} of these are absent from OpenAPI.',
    '', 'Numbers are live HTTP statuses. A dash means untested. Multiple codes can reflect different adapter modes, permissions or a read after deletion. See [the report](README.md) for scope definitions and caveats.',
    '', 'The OpenAPI column records the release YAML. Every method links to the corresponding release handler. Authentication catch-all handlers count once per verb. UI server actions are excluded.',
    '', '| Method | Route | OpenAPI | Jobs | Reader | Broad | Templates | Channels |','|---|---|---|---|---|---|---|---|']
for key in sorted(methods):
    path,verb = key
    url = 'https://github.com/Skyfay/DBackup/blob/v5.1.0/'+str(sources[path].relative_to(root)).replace('[','%5B').replace(']','%5D')
    codes = [' / '.join(map(str,sorted(seen[key][profile]))) or '–' for profile in ('jobs','reader','broad','templates','channels')]
    lines.append('| '+' | '.join([f'[{verb}]({url})',f'`{path}`','yes' if key in spec else 'no',*codes])+' |')
(here/'COVERAGE.md').write_text('\n'.join(lines)+'\n')
print(lines[2])
