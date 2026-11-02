"""Download explicit public Maven candidates to local Wave D evidence only."""
import concurrent.futures
import hashlib
import io
import json
import pathlib
import urllib.request
import zipfile

BASE = 'https://repo.maven.apache.org/maven2/com/tencent/imsdk/imsdk-plus/'
OUT = pathlib.Path('.rollback/waved-im-candidates')
OUT.mkdir(parents=True, exist_ok=True)


def inspect(version):
    url = BASE + f'{version}/imsdk-plus-{version}.aar'
    path = OUT / f'imsdk-plus-{version}.aar'
    if not path.exists():
        with urllib.request.urlopen(url, timeout=120) as source, path.open('wb') as dest:
            while chunk := source.read(1024 * 1024):
                dest.write(chunk)
    with zipfile.ZipFile(path) as aar:
        jar_bytes = aar.read('classes.jar')
        with zipfile.ZipFile(io.BytesIO(jar_bytes)) as jar:
            names = set(jar.namelist())
            classes = {name: 'com/tencent/imsdk/v2/' + name + '.class' in names
                       for name in ('V2TIMMessageQuoteInfo', 'V2TIMStreamElem')}
    result = {'version': version, 'url': url, 'aarSha256': hashlib.sha256(path.read_bytes()).hexdigest(),
              'classesJarSha256': hashlib.sha256(jar_bytes).hexdigest(), 'classes': classes}
    print(json.dumps(result), flush=True)
    return result


with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:
    results = list(pool.map(inspect, ['8.8.7375', '8.9.7511', '8.9.7515', '8.9.7516', '8.9.7537', '8.9.7540', '8.9.7545', '9.0.7652']))
(OUT / 'binary-check.json').write_text(json.dumps(results, indent=2) + '\n', encoding='utf-8')
