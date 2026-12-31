"""Build a Kindle release from a fixed list. Never package settings, logs or books."""
import hashlib
import os
from pathlib import Path
import subprocess
import tempfile
import xml.etree.ElementTree as ET
from zipfile import ZipFile, ZipInfo, ZIP_DEFLATED

root = Path(__file__).resolve().parents[1]
native = root / 'native'
version = ET.parse(native / 'config.xml').findtext('information/version')
out = root / 'dist'
out.mkdir(exist_ok=True)
target = out / f'Folheia-Kindle-{version}.zip'
env = dict(os.environ, GOOS='linux', GOARCH='arm', GOARM='7', CGO_ENABLED='0')


def go(*args):
    return subprocess.check_output(['go', *args], cwd=native, env=env, text=True).strip()


def text(path):
    return path.read_text(encoding='utf-8').encode('utf-8')


with tempfile.TemporaryDirectory() as tmp:
    binary = Path(tmp) / 'folheia'
    go('build', '-mod=readonly', '-buildvcs=false', '-trimpath', '-ldflags', '-s -w', '-o', str(binary), '.')
    data = binary.read_bytes()
    if data[:6] != b'\x7fELF\x01\x01' or int.from_bytes(data[18:20], 'little') != 40:
        raise RuntimeError('Expected ARM ELF32')
    legal = [b'Go\n' + text(Path(go('env', 'GOROOT')) / 'LICENSE')]
    modules = go('list', '-deps', '-f', '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Dir}}{{end}}{{end}}', '.')
    for module in sorted(set(modules.splitlines())):
        name, path = module.split('|', 1)
        legal.append(name.encode() + b'\n' + text(Path(path) / 'LICENSE'))
        if name == 'golang.org/x/image':
            legal.append(text(Path(path) / 'font/gofont/ttfs/README'))
    files = {'folheia': data, 'LICENCAS.txt': b'\n\n'.join(legal)}
    for name in ('config.xml', 'menu.json', 'LEIA-ME.txt'):
        files[name] = text(native / name)
    for name in ('cacert.pem', 'LICENSE-certifi.txt'):
        files[name] = text(root / 'folheia.koplugin' / name)
    with ZipFile(target, 'w') as z:
        entries = {'extensions/folheia/' + k: v for k, v in files.items()}
        entries['documents/Folheia-Kindle.sh'] = text(native / 'Folheia-Kindle.sh')
        for name, content in entries.items():
            info = ZipInfo(name)
            info.create_system = 3
            info.external_attr = (0o100755 if name.endswith(('/folheia', '.sh')) else 0o100644) << 16
            z.writestr(info, content, compress_type=ZIP_DEFLATED)
    with ZipFile(target) as z:
        if z.testzip() or any(z.read(k) != v for k, v in entries.items()):
            raise RuntimeError('Package verification failed')

digest = hashlib.sha256(target.read_bytes()).hexdigest()
target.with_suffix('.zip.sha256').write_text(f'{digest}  {target.name}\n', encoding='ascii', newline='\n')
print(target.name, digest)
