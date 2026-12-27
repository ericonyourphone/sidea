#!/usr/bin/env python3
"""Recover package updates from an existing release's verified assets."""
import argparse
import base64
import hashlib
import json
from pathlib import Path
import re
import subprocess


def api(path, payload=None):
    cmd = ['gh', 'api', path]
    if payload is not None:
        cmd += ['--method', 'PUT', '--input', '-']
    return json.loads(subprocess.check_output(
        cmd, input=json.dumps(payload).encode() if payload is not None else None))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tag', required=True)
    parser.add_argument('--assets', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--publish', action='store_true')
    args = parser.parse_args()
    if not re.fullmatch(r'v\d+\.\d+\.\d+', args.tag):
        parser.error('Only stable version tags such as v0.1.1 are supported')
    version = args.tag[1:]
    sums = {}
    for line in (args.assets / 'checksums.txt').read_text().splitlines():
        if not line.strip():
            continue
        digest, name = line.split()
        if not re.fullmatch(r'[0-9a-f]{64}', digest) or Path(name).name != name:
            raise ValueError('Invalid release checksum entry')
        sums[name] = digest
    expected = {f'sidea_{version}_{os}_{arch}.{ext}'
                for os, ext in [('darwin', 'tar.gz'), ('linux', 'tar.gz'), ('windows', 'zip')]
                for arch in ['amd64', 'arm64']}
    if set(sums) != expected:
        raise ValueError('Release does not have the expected six platform checksums')
    for name, digest in sums.items():
        if hashlib.sha256((args.assets / name).read_bytes()).hexdigest() != digest:
            raise ValueError(f'Checksum mismatch: {name}')
    print('All six published archives match checksums.txt')
    args.output.mkdir(parents=True, exist_ok=True)
    pending = []
    for repo, filename in [('homebrew-sidea', 'sidea.rb'), ('scoop-sidea', 'sidea.json')]:
        endpoint = f'repos/ericonyourphone/{repo}/contents/{filename}'
        current = api(endpoint)
        original = base64.b64decode(current['content']).decode()
        if filename.endswith('.rb'):
            version_match = re.search(r'^(\s*version\s+")([^"]+)(")', original, re.M)
            if not version_match:
                raise ValueError('Could not find version line in Homebrew formula')
            old = version_match.group(2)
            updated = re.sub(
                r'^(\s*version\s+")[^"]+(")',
                lambda m: f'{m.group(1)}{version}{m.group(2)}',
                original,
                count=1,
                flags=re.M,
            )
            def replace_hash(match):
                url = re.sub(
                    rf'/releases/download/v{re.escape(old)}/',
                    f'/releases/download/{args.tag}/',
                    match.group(1),
                )
                url = re.sub(
                    rf'(sidea_){re.escape(old)}(_)',
                    rf'\g<1>{version}\g<2>',
                    url,
                )
                name = url.rsplit('/', 1)[-1]
                if name not in sums:
                    raise ValueError(f'Unexpected Homebrew archive name: {name}')
                return f'url "{url}"{match.group(2)}sha256 "{sums[name]}"'
            updated, count = re.subn(r'url "([^"]+)"(\s+)sha256 "[0-9a-f]+"', replace_hash, updated)
            if count != 4:
                raise ValueError(f'Expected four Homebrew platform URLs, found {count}')
        else:
            manifest = json.loads(original)
            manifest['version'] = version
            for arch, platform in [('64bit', 'amd64'), ('arm64', 'arm64')]:
                name = f'sidea_{version}_windows_{platform}.zip'
                manifest['architecture'][arch]['url'] = (
                    f'https://github.com/ericonyourphone/sidea/releases/download/{args.tag}/{name}')
                manifest['architecture'][arch]['hash'] = sums[name]
            updated = json.dumps(manifest, indent=4) + '\n'
        (args.output / filename).write_text(updated)
        pending.append((endpoint, current['sha'], original, updated))
    # Prepare and validate both files before writing either repository.
    subprocess.run(['ruby', '-c', str(args.output / 'sidea.rb')], check=True)
    for endpoint, sha, original, updated in pending:
        if updated == original:
            print(f'Already current: {endpoint}')
        elif args.publish:
            result = api(endpoint, {'message': f'Update Side A to {args.tag}',
                         'sha': sha, 'content': base64.b64encode(updated.encode()).decode()})
            print(f'Updated {result["content"]["html_url"]}')
        else:
            print(f'Prepared: {endpoint}')


if __name__ == '__main__':
    main()
