#!/usr/bin/env bash
set -euo pipefail
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
tmp=$(mktemp -d);trap 'rm -rf "$tmp"' EXIT
root="$tmp/dists/stable"
mkdir -p "$root/main/binary-amd64"
printf 'Package: fixture\nVersion: 1\n' > "$root/main/binary-amd64/Packages"
gzip -n -c "$root/main/binary-amd64/Packages" > "$root/main/binary-amd64/Packages.gz"
"$here/generate_apt_release.sh" "$tmp"
python3 - "$root" <<'PY'
import hashlib,sys
from pathlib import Path
root=Path(sys.argv[1]);algo=None;seen=set()
for row in (root/'Release').read_text().splitlines():
    if row in ('MD5Sum:','SHA1:','SHA256:','SHA512:'):
        algo={'MD5Sum:':'md5','SHA1:':'sha1','SHA256:':'sha256','SHA512:':'sha512'}[row]
    elif algo and row.startswith(' '):
        digest,n,path=row.split(maxsplit=2)
        assert path not in ('Release','Release.new','Release.gpg','InRelease')
        data=(root/path).read_bytes()
        assert len(data)==int(n) and hashlib.new(algo,data).hexdigest()==digest
        seen.add((algo,path))
assert ('sha256','main/binary-amd64/Packages') in seen
assert ('sha256','main/binary-amd64/Packages.gz') in seen
print(len(seen),'Release checksum rows verified; no self-digest')
PY
# Fixture signing key is disposable, not the production package signing key.
gnupg="$tmp/gnupg";mkdir -m 700 "$gnupg"
gpg --homedir "$gnupg" --batch --pinentry-mode loopback --passphrase '' --quick-generate-key "Disposable Packaging Fixture <fixture@example.invalid>" rsa1024 sign 1d >/dev/null 2>&1
gpg --homedir "$gnupg" --batch --export > "$tmp/test-keyring.gpg"
gpg --homedir "$gnupg" --batch --yes --armor --detach-sign -o "$root/Release.gpg" "$root/Release"
gpg --homedir "$gnupg" --batch --yes --clearsign -o "$root/InRelease" "$root/Release"
gpgv --keyring "$tmp/test-keyring.gpg" "$root/Release.gpg" "$root/Release"
gpgv --keyring "$tmp/test-keyring.gpg" "$root/InRelease"
