"""Audit Gradle-resolved PUBLIC Maven coordinates with OSV; never uploads source.

Run from workspace root after wavedExportDependencies completes:
  python .tools/waved-osv-audit.py --input .rollback/waved-dependencies.json --output .rollback/waved-osv
Default scope: :app releaseValidationRuntimeClasspath. --all-scopes is explicit.
No dependency upgrades, build changes, submission, deployment or device actions.
"""
import argparse
import collections
import datetime
import hashlib
import json
import pathlib
import re
import time
import urllib.error
import urllib.parse
import urllib.request

API = 'https://api.osv.dev/v1/'


def save(path, value):
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + '\n', encoding='utf-8')


def request(path, data=None):
    body = None if data is None else json.dumps(data).encode('utf-8')
    req = urllib.request.Request(API + path, data=body,
                                 headers={'Content-Type': 'application/json', 'User-Agent': 'UGB-public-Maven-audit/1'})
    for attempt in range(4):
        try:
            with urllib.request.urlopen(req, timeout=60) as response:
                return json.load(response)
        except urllib.error.HTTPError as exc:
            if exc.code not in (429, 500, 502, 503, 504) or attempt == 3:
                raise
        except (TimeoutError, urllib.error.URLError):
            if attempt == 3:
                raise
        time.sleep(2 ** attempt)
    raise RuntimeError('OSV unavailable')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--input', required=True, type=pathlib.Path)
    parser.add_argument('--output', required=True, type=pathlib.Path)
    parser.add_argument('--all-scopes', action='store_true')
    args = parser.parse_args()
    inventory = json.loads(args.input.read_text(encoding='utf-8-sig'))
    rows = [r for r in inventory['configurations'] if args.all_scopes or (
        r['project'] == inventory['primaryProject'] and r['configuration'] == inventory['primaryConfiguration'])]
    if not rows or inventory.get('errors') or any(r['unresolved'] for r in rows):
        raise SystemExit('Incomplete/missing Gradle graph; resolve graph errors before vulnerability audit')
    scopes = collections.defaultdict(list)
    parents = collections.defaultdict(set)
    for row in rows:
        for edge in row.get('edges', []):
            parents[edge['selected']].add(edge['from'])
        for module in row['modules']:
            group, artifact, version = module['group'], module['name'], module['version']
            # Only syntactically valid Maven coordinates are sent; no file paths,
            # selectors, source, dependency graph, repository URLs or credentials.
            if not all(re.fullmatch(r'[A-Za-z0-9_.+~-]+', v) for v in (group, artifact, version)):
                raise SystemExit('Unexpected coordinate characters; inspect inventory locally')
            scopes[(group + ':' + artifact, version)].append(row['project'] + ':' + row['configuration'])
    packages = sorted(scopes)
    args.output.mkdir(parents=True, exist_ok=True)
    # A failed rerun must never leave an earlier successful audit looking current.
    save(args.output / 'audit.json', {'status': 'INCOMPLETE',
        'inventorySha256': hashlib.sha256(args.input.read_bytes()).hexdigest(),
        'startedAtUtc': datetime.datetime.now(datetime.timezone.utc).isoformat()})
    queries = [{'package': {'ecosystem': 'Maven', 'name': name}, 'version': version}
               for name, version in packages]
    save(args.output / 'public-query-payload.json', {'queries': queries})
    ids_by_package = collections.defaultdict(set)
    page_index = 0
    for start in range(0, len(queries), 100):
        pending = [(i, queries[i]) for i in range(start, min(start + 100, len(queries)))]
        while pending:
            result = request('querybatch', {'queries': [q for _, q in pending]})
            save(args.output / f'querybatch-{page_index:04d}.json', result)
            page_index += 1
            responses = result.get('results', [])
            if len(responses) != len(pending):
                raise RuntimeError('OSV batch result count mismatch')
            next_pending = []
            for (index, query), response in zip(pending, responses):
                if 'error' in response:
                    raise RuntimeError(f'OSV query error for {packages[index]}: {response["error"]}')
                ids_by_package[index].update(v['id'] for v in response.get('vulns', []))
                if response.get('next_page_token'):
                    next_pending.append((index, dict(query, page_token=response['next_page_token'])))
            pending = next_pending
    documents = {}
    for osv_id in sorted(set().union(*ids_by_package.values()) if ids_by_package else set()):
        document = request('vulns/' + urllib.parse.quote(osv_id, safe=''))
        documents[osv_id] = document
        save(args.output / (re.sub(r'[^A-Za-z0-9_.-]', '_', osv_id) + '.json'), document)
    findings = []
    for index, ids in sorted(ids_by_package.items()):
        name, version = packages[index]
        for osv_id in sorted(ids):
            doc = documents[osv_id]
            affected = [a for a in doc.get('affected', []) if a.get('package', {}).get('ecosystem') == 'Maven'
                        and a.get('package', {}).get('name') == name]
            fixed = sorted({e['fixed'] for a in affected for r in a.get('ranges', [])
                            for e in r.get('events', []) if 'fixed' in e})
            references = doc.get('references', [])
            findings.append({'package': name, 'resolvedVersion': version, 'id': osv_id,
                'aliases': doc.get('aliases', []), 'summary': doc.get('summary'),
                'withdrawn': doc.get('withdrawn'), 'severity': doc.get('severity', []),
                'databaseSpecific': doc.get('database_specific', {}), 'scopes': sorted(set(scopes[(name, version)])),
                'dependencyParents': sorted(parents[name + ':' + version]),
                'fixedVersionsFromAllRanges': fixed, 'affectedRecords': affected,
                'advisorySources': [r['url'] for r in references if r.get('type') in ('ADVISORY', 'REPORT', 'FIX', 'EVIDENCE')],
                'reachability': 'UNREVIEWED: coordinate match only; inspect vulnerable symbol and attacker-controlled entry, then R8 final artifact. Fixed range branches are not automatically interchangeable.'})
    report = {'schemaVersion': 1, 'status': 'COMPLETE', 'queriedAtUtc': datetime.datetime.now(datetime.timezone.utc).isoformat(),
        'inventorySha256': hashlib.sha256(args.input.read_bytes()).hexdigest(),
        'scope': 'all-exported-scopes' if args.all_scopes else 'primary-release-runtime',
        'packageVersionCount': len(packages), 'advisoryMatchCount': len(findings),
        'uniqueAdvisoryCount': len(documents), 'findings': findings,
        'limitations': inventory.get('limitations', []) + ['No OSV match does not establish absence of vulnerabilities. No static/dynamic reachability test is performed.']}
    save(args.output / 'audit.json', report)
    print(json.dumps({k: report[k] for k in ('scope', 'packageVersionCount', 'advisoryMatchCount', 'uniqueAdvisoryCount')}, ensure_ascii=False))
    for finding in findings:
        print(f"{finding['package']}:{finding['resolvedVersion']} {finding['id']} fixed={','.join(finding['fixedVersionsFromAllRanges']) or 'unknown'} {finding['summary']}")


if __name__ == '__main__':
    main()
