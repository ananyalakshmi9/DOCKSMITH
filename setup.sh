#!/bin/bash
set -e

MDIR="$HOME/.docksmith"
mkdir -p "$MDIR/images" "$MDIR/layers" "$MDIR/cache"

echo "Downloading python:3.11-slim via docker export..."
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

docker create --name docksmith_ext python:3.11-slim
docker export docksmith_ext -o "$TMP/layer.tar"
docker rm docksmith_ext 2>/dev/null

cd "$TMP"
mkdir rootfs
tar -xf layer.tar -C rootfs

cd rootfs
find . -print0 | LC_ALL=C sort -z | tar --mtime='1970-01-01 00:00:00Z' --format=gnu --numeric-owner -cf ../clean.tar --null -T -
cd ..

LAYER=$(sha256sum clean.tar | awk '{print $1}')
mv clean.tar "$MDIR/layers/sha256:${LAYER}.tar"

cat <<EOF > manifest.json
{
  "name": "python",
  "tag": "3.11-slim",
  "digest": "",
  "created": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "config": {
    "Env": ["PATH=/usr/local/bin:/usr/bin:/bin"],
    "Cmd": ["python3"],
    "WorkingDir": "/"
  },
  "layers": [
    { "digest": "sha256:${LAYER}", "size": $(stat -c%s "$MDIR/layers/sha256:${LAYER}.tar"), "createdBy": "Import python base image" }
  ]
}
EOF
MANIFEST=$(sha256sum manifest.json | awk '{print $1}')
jq --arg div "sha256:${MANIFEST}" '.digest = $div' manifest.json > "$MDIR/images/python_3.11-slim.json"

echo "Setup complete. docksmith is ready."
