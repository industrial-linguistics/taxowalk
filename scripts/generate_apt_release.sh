#!/usr/bin/env bash
set -euo pipefail
# Generate out of tree so Release cannot be included in its own digest list.
root=$(cd "${1:?APT repository directory required}" && pwd)
cd "$root"
dist=dists/stable
[[ -d "$dist/main/binary-amd64" ]]
# The publisher builds a fresh repo. Refuse ambiguous stale metadata rather
# than hash an existing Release/Release.new or silently remove old signatures.
for name in Release Release.new Release.gpg InRelease; do
    [[ ! -e "$dist/$name" ]] || { echo "Fresh repository required: $dist/$name exists" >&2; exit 1; }
done
tmp=$(mktemp "$root/.Release.XXXXXXXX")
trap 'rm -f "$tmp"' EXIT
apt-ftparchive \
    -o APT::FTPArchive::Release::Suite="stable" \
    -o APT::FTPArchive::Release::Codename="stable" \
    -o APT::FTPArchive::Release::Components="main" \
    -o APT::FTPArchive::Release::Architectures="amd64" \
    -o APT::FTPArchive::Release::Description="taxowalk apt repository" \
    release "$dist" > "$tmp"
mv "$tmp" "$dist/Release"
