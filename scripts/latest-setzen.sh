#!/bin/bash
#
# Hängt die beweglichen Namen des Pakets um: `latest` auf die höchste Version, `1.2` auf die
# höchste ihrer Reihe. docker-publish.yml ruft das Skript am Ende des Tag-Laufs; einen anderen
# Weg zu `latest` gibt es nicht.
#
#   1. Nur vorwärts, wie update.sh: Migrationen laufen nie zurück, und alter Code träfe auf ein
#      neueres Schema. Ein wiederholter Lauf einer alten Version lässt beide Namen stehen.
#   2. Die Versionen werden hier gelesen, nicht am Anfang des Laufs: Zwei Versionen kurz
#      nacheinander bauen gleichzeitig, und die ältere kann später fertig werden.
#   3. Umgehängt statt neu gebaut: `latest` ist danach dasselbe Paket wie die Version, mit
#      demselben Digest.
#
# Aufruf (die Version muss in der Registry liegen):
#   ./scripts/latest-setzen.sh v1.2.3
# An einer eigenen Registry nachstellen:
#   PAKET=localhost:5000/probe ./scripts/latest-setzen.sh v1.2.3
set -euo pipefail

TAG="${1:?Aufruf mit der Version, etwa: ./scripts/latest-setzen.sh v1.2.3}"
PAKET="${PAKET:-ghcr.io/uuuxy/bibliothek}"

ALLE=$(git ls-remote --tags --refs origin 'v*')
VERSIONEN=$(printf '%s\n' "$ALLE" | sed 's|.*refs/tags/||' | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V || true)
if ! printf '%s\n' "$VERSIONEN" | grep -qxF "$TAG"; then
    echo "::error::$TAG steht nicht unter den Versionen des Repositorys (Muster v1.2.3) — latest bleibt stehen."
    exit 1
fi

HOECHSTE=$(printf '%s\n' "$VERSIONEN" | tail -1)
REIHE="${TAG%.*}"
HOECHSTE_DER_REIHE=$(printf '%s\n' "$VERSIONEN" | grep -F "${REIHE}." | tail -1)

NAMEN=()
[ "$TAG" != "$HOECHSTE_DER_REIHE" ] || NAMEN+=(--tag "$PAKET:${REIHE#v}")
[ "$TAG" != "$HOECHSTE" ] || NAMEN+=(--tag "$PAKET:latest")
if [ "${#NAMEN[@]}" -gt 0 ]; then
    docker buildx imagetools create "${NAMEN[@]}" "$PAKET:${TAG#v}"
fi

if [ "$TAG" = "$HOECHSTE" ]; then
    echo "latest zeigt auf $TAG."
else
    echo "::notice::latest bleibt stehen: $HOECHSTE ist höher als $TAG."
fi
