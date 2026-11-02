"""Offline deploy fault tests; all files stay under ugb-server/bin, no real docker/network."""
import hashlib
import io
import os
from pathlib import Path
import shutil
import subprocess
import tarfile
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]
BASH = Path('C:/Program Files/Git/bin/bash.exe') if os.name == 'nt' else Path('/bin/bash')

def posix(path):
    value = str(path).replace('\\', '/')
    return '/' + value[0].lower() + value[2:] if os.name == 'nt' else value

@unittest.skipUnless(os.name == 'nt', 'Windows packaging regression')
class WindowsPackageTests(unittest.TestCase):
    def test_real_package_has_linux_text_and_matching_checksums(self):
        env = dict(os.environ)
        # pwsh can export its PS7 module path; let Windows PowerShell 5.1
        # discover its own built-in modules rather than importing PS7 ones.
        env.pop('PSModulePath',None)
        result = subprocess.run(['powershell.exe', '-NoProfile', '-File', str(ROOT / 'deploy/deploy.ps1'), '-PackageOnly'], capture_output=True, text=True, timeout=120, env=env)
        self.assertEqual(result.returncode, 0, result.stderr)
        line = next(x for x in result.stdout.splitlines() if x.startswith('Release package: '))
        stage = Path(line.removeprefix('Release package: '))
        self.assertEqual(stage.parent.resolve(), (ROOT / 'bin/releases').resolve())
        for name in ('Dockerfile.ugb','docker-compose.yml','ugb-api.conf','ugb_deploy.sh'):
            data = (stage / name).read_bytes()
            self.assertNotIn(b'\r',data,name)
            self.assertFalse(data.startswith(b'\xef\xbb\xbf'),name)
        syntax = subprocess.run([str(BASH), '-n', posix(stage / 'ugb_deploy.sh')], capture_output=True)
        self.assertEqual(syntax.returncode,0,syntax.stderr)
        for line in (stage / 'SHA256SUMS').read_text().splitlines():
            digest,name=line.split('  ',1)
            self.assertEqual(hashlib.sha256((stage / name).read_bytes()).hexdigest(),digest)

class DeploymentTests(unittest.TestCase):
    def setUp(self):
        (ROOT / 'bin').mkdir(exist_ok=True)
        self.tmp = tempfile.TemporaryDirectory(dir=ROOT / 'bin', prefix='deploy-test-')
        self.root = Path(self.tmp.name)
        self.run = self.root / 'run'
        self.stage = self.run / 'releases' / 'test-release' / 'staging'
        self.stage.mkdir(parents=True)
        self.fake = self.root / 'fakebin'
        self.fake.mkdir()
        self.proxy = self.root / 'proxy.conf'
        self.proxy.write_text('old-proxy')
        (self.run / '.env').write_text('UGB_IMAGE=old-image\nTEST_ONLY=fixture\n')
        (self.run / 'docker-compose.yml').write_text('old-compose')
        (self.root / 'image').write_text('old-image')
        self.env = dict(os.environ, UGB_DEPLOY_RUN=posix(self.run), UGB_DEPLOY_PROXY=posix(self.proxy),
                        UGB_DEPLOY_ENTRYPOINT=posix(self.root / 'entry.sh'), FAKE_ROOT=posix(self.root))
        self.env['PATH'] = str(self.fake) + os.pathsep + self.env['PATH']
        self.shim('docker', '''
if [[ "$*" == *"image inspect"* ]]; then
 if [[ "$*" == *schema.min* ]]; then echo 72
 elif [[ "$*" == *schema.max* ]]; then echo 73
 elif [[ "$*" == *schema.target* ]]; then echo 72
 elif [[ "$*" == *auth.protocol* && "$*" == *new-image* ]]; then echo 2
 elif [[ "$*" == *".Id"* ]]; then echo new-image; fi
elif [[ "$1" == inspect ]]; then cat "$FAKE_ROOT/image"
elif [[ "$*" == *"up -d api"* ]]; then
 if [[ "$FAULT" == switch && "$UGB_IMAGE" != old-image ]]; then exit 1; fi
 if [[ "$FAULT" == rollback && "$UGB_IMAGE" == old-image ]]; then exit 1; fi
 echo "$UGB_IMAGE" > "$FAKE_ROOT/image"
elif [[ "$*" == *"nginx -t"* && ( "$FAULT" == proxy || "$FAULT" == rollback ) && ! -f "$FAKE_ROOT/failed-once" ]]; then
 touch "$FAKE_ROOT/failed-once"; exit 1
elif [[ "$*" == *"run --rm migrate"* && "$FAULT" == migration ]]; then exit 1
fi
''')
        self.shim('curl', '''
printf '{"data":{"status":"ready"}}'
''')
        self.shim('sleep', 'exit 0')
        self.shim('flock', '[[ "$FAULT" != lock ]]')
        if os.name == 'nt':
            self.shim('python3', "exec '/c/Program Files/Python312/python.exe' \"$@\"")
        # Bash functions avoid repeated MSYS shell startup overhead on Windows.
        functions = self.fake / 'functions.sh'
        definitions = []
        for name in ('docker', 'curl', 'sleep', 'flock'):
            body = (self.fake / name).read_text().split('\n', 1)[1].replace('exit ', 'return ')
            definitions.append(name + '(){\n' + body + '\n}\n')
        if os.name == 'nt':
            definitions.append('python3(){ command "/c/Program Files/Python312/python.exe" "$@"; }\n')
        functions.write_text(''.join(definitions), newline='\n')
        self.env['BASH_ENV'] = posix(functions)
        for f in ('Dockerfile.ugb', 'ugb_deploy.sh'):
            shutil.copy(ROOT / 'deploy' / f, self.stage / f)
        (self.stage / 'docker-compose.yml').write_text('new-compose')
        (self.stage / 'ugb-api.conf').write_text('new-proxy')
        (self.stage / 'metadata').write_text('release=test-release\nschema_target=72\nschema_source_min=72\nschema_min=72\nschema_max=73\n', newline='\n')
        with tarfile.open(self.stage / 'ugb-server.tgz', 'w:gz') as archive:
            data = b'module fixture\n'
            info = tarfile.TarInfo('go.mod'); info.size = len(data)
            archive.addfile(info, io.BytesIO(data))
        self.names = ['Dockerfile.ugb', 'ugb_deploy.sh', 'docker-compose.yml', 'ugb-api.conf', 'metadata', 'ugb-server.tgz']
        self.checksums()

    def checksums(self):
        names = self.names
        (self.stage / 'SHA256SUMS').write_text(''.join(hashlib.sha256((self.stage / n).read_bytes()).hexdigest() + '  ' + n + '\n' for n in names), newline='\n')

    def shim(self, name, body):
        p = self.fake / name
        p.write_text('#!/usr/bin/env bash\n' + body + '\n', newline='\n')
        p.chmod(0o755)

    def tearDown(self):
        self.tmp.cleanup()

    def invoke(self, *args, fault='', entry=False):
        env = dict(self.env, FAULT=fault)
        script = self.root / 'entry.sh' if entry else self.stage / 'ugb_deploy.sh'
        log = self.root / 'command.log'
        with log.open('w') as output:
            process = subprocess.Popen([str(BASH), posix(script), *args], cwd=self.root if entry else self.stage,
                                       env=env, stdout=output, stderr=subprocess.STDOUT)
            try:
                process.wait(timeout=60)
            except subprocess.TimeoutExpired:
                if os.name == 'nt':
                    subprocess.run(['taskkill', '/PID', str(process.pid), '/T', '/F'], capture_output=True)
                else:
                    process.kill()
                process.wait(timeout=5)
                self.fail('Deployment test timed out:\n' + log.read_text())
        return subprocess.CompletedProcess(process.args, process.returncode, log.read_text(), '')

    def test_success_and_rollback_from_other_directory(self):
        p = self.invoke('--release', 'test-release')
        self.assertEqual(p.returncode, 0, p.stdout + p.stderr)
        self.assertEqual((self.run / '.current-release').read_text().strip(), 'test-release')
        p = self.invoke('--rollback', entry=True)
        self.assertEqual(p.returncode, 0, p.stdout + p.stderr)
        self.assertEqual((self.run / '.last-good-image').read_text().strip(), 'old-image')
        self.assertEqual((self.run / 'docker-compose.yml').read_text(), 'old-compose')
        self.assertEqual(self.proxy.read_text(), 'old-proxy')

    def test_failed_switch_restores_configuration(self):
        p = self.invoke('--release', 'test-release', fault='switch')
        self.assertNotEqual(p.returncode, 0)
        self.assertEqual((self.run / 'releases/test-release/status').read_text().strip(), 'ROLLED_BACK', p.stdout+p.stderr)
        self.assertEqual((self.run / '.last-good-image').read_text().strip(), 'old-image')

    def test_new_runtime_can_migrate_reviewed_older_source_and_rollback(self):
        (self.stage / 'metadata').write_text('release=test-release\nschema_target=73\nschema_source_min=72\nschema_min=73\nschema_max=73\n', newline='\n')
        self.checksums()
        p = self.invoke('--release', 'test-release')
        self.assertEqual(p.returncode, 0, p.stdout)
        self.assertEqual((self.run / '.schema-version').read_text().strip(), '73')
        p = self.invoke('--rollback', entry=True)
        self.assertEqual(p.returncode, 0, p.stdout)
        self.assertEqual((self.root / 'image').read_text().strip(), 'old-image')

    def test_unreviewed_migration_source_is_rejected_before_switch(self):
        (self.run / '.schema-version').write_text('71\n')
        p = self.invoke('--release', 'test-release')
        self.assertNotEqual(p.returncode, 0)
        self.assertIn('unsupported source schema', p.stdout)
        self.assertEqual((self.root / 'image').read_text().strip(), 'old-image')

    def test_protocol_floor_blocks_legacy_rollback_before_mutation(self):
        p = self.invoke('--release', 'test-release')
        self.assertEqual(p.returncode, 0, p.stdout)
        (self.run / '.auth-protocol-floor').write_text('2\n')
        p = self.invoke('--rollback', entry=True)
        self.assertNotEqual(p.returncode, 0)
        self.assertIn('security protocol is incompatible', p.stdout)
        self.assertEqual((self.root / 'image').read_text().strip(), 'ugb-server:test-release')
        self.assertEqual((self.run / '.current-release').read_text().strip(), 'test-release')
        self.assertEqual((self.run / 'docker-compose.yml').read_text(), 'new-compose')

    def test_bad_proxy_restores_previous_proxy(self):
        p = self.invoke('--release', 'test-release', fault='proxy')
        self.assertNotEqual(p.returncode, 0)
        self.assertEqual(self.proxy.read_text(), 'old-proxy')
        self.assertEqual((self.run / 'releases/test-release/status').read_text().strip(), 'ROLLED_BACK', p.stdout+p.stderr)

    def test_asset_floor_rejects_legacy_rollback_before_mutation(self):
        p = self.invoke('--release', 'test-release')
        self.assertEqual(p.returncode, 0, p.stdout)
        (self.run / '.asset-protocol-floor').write_text('1\n')
        p = self.invoke('--rollback', entry=True)
        self.assertNotEqual(p.returncode, 0)
        self.assertIn('protocol is incompatible', p.stdout)
        self.assertEqual((self.root / 'image').read_text().strip(), 'ugb-server:test-release')

    def test_asset_activation_requires_running_compatible_baseline(self):
        with (self.run / '.env').open('a') as f:
            f.write('UGB_SECURITY_ASSETS_V3=true\n')
        p = self.invoke('--release', 'test-release')
        self.assertNotEqual(p.returncode, 0)
        self.assertIn('asset-compatible rollback baseline', p.stdout)
        self.assertEqual((self.root / 'image').read_text().strip(), 'old-image')

    def test_client_floor_rejects_legacy_rollback_before_mutation(self):
        p = self.invoke('--release', 'test-release')
        self.assertEqual(p.returncode, 0, p.stdout)
        (self.run / '.client-protocol-floor').write_text('1\n')
        p = self.invoke('--rollback', entry=True)
        self.assertNotEqual(p.returncode, 0)
        self.assertIn('protocol is incompatible', p.stdout)
        self.assertEqual((self.root / 'image').read_text().strip(), 'ugb-server:test-release')

    def test_chat_floor_rejects_pre_retry_backend_without_mutation(self):
        p = self.invoke('--release', 'test-release')
        self.assertEqual(p.returncode, 0, p.stdout)
        (self.run / '.chat-protocol-floor').write_text('1\n')
        before_env = (self.run / '.env').read_bytes()
        p = self.invoke('--rollback', entry=True)
        self.assertNotEqual(p.returncode, 0)
        self.assertIn('protocol is incompatible', p.stdout)
        self.assertEqual((self.root / 'image').read_text().strip(), 'ugb-server:test-release')
        self.assertEqual((self.run / '.current-release').read_text().strip(), 'test-release')
        self.assertEqual((self.run / '.env').read_bytes(), before_env)
        self.assertEqual(self.proxy.read_text(), 'new-proxy')

    def test_numeric_truthy_flag_cannot_bypass_asset_floor(self):
        with (self.run / '.env').open('a') as f:
            f.write('export UGB_SECURITY_ASSETS_V3 = "1" # explicit activation\n')
        p = self.invoke('--release', 'test-release')
        self.assertNotEqual(p.returncode, 0)
        self.assertIn('asset-compatible rollback baseline', p.stdout)
        self.assertEqual((self.root / 'image').read_text().strip(), 'old-image')

    def test_rollback_failure_is_explicit(self):
        p = self.invoke('--release', 'test-release', fault='rollback')
        self.assertNotEqual(p.returncode, 0)
        self.assertEqual((self.run / 'releases/test-release/status').read_text().strip(), 'ROLLBACK_FAILED', p.stdout+p.stderr)

    def test_migration_failure_does_not_switch(self):
        p = self.invoke('--release', 'test-release', fault='migration')
        self.assertNotEqual(p.returncode, 0)
        self.assertEqual((self.root / 'image').read_text().strip(), 'old-image')
        self.assertEqual((self.run / 'docker-compose.yml').read_text(), 'old-compose')

if __name__ == '__main__':
    unittest.main()
