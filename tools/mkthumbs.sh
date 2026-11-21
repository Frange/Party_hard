#!/bin/bash
# Regenera assets/thumbs/<icono>.png (320x180) de cada fiesta de la campaña, en silencio.
# Uso (desde la raíz del proyecto): tools/mkthumbs.sh [N ...]   (sin argumentos: todas)
# Compila a una carpeta temporal y ejecuta desde una COPIA de assets (nunca toca progress/settings).
set -e
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
(cd "$ROOT" && go build -o "$TMP/ph" .)
cp -R "$ROOT/assets" "$TMP/assets"
rm -f "$TMP/assets/progress.json"* "$TMP/assets/settings.json"* "$TMP/assets/editor_prefs.json"*
mkdir -p "$ROOT/assets/thumbs"
cd "$TMP"
"$TMP/ph" -thumblist | while read -r n icon; do
  if [ $# -gt 0 ] && ! printf '%s\n' "$@" | grep -qx "$n"; then continue; fi
  PH_QUIET=1 nice -n 19 "$TMP/ph" -level "$n" -partiesopen 26 -thumb -shottick 40 -shot "$ROOT/assets/thumbs/$icon.png" >/dev/null 2>&1 || true
  echo "$n $icon"
done
# la Isla Nublada (secreta, fuera de la lista de la campaña)
if [ $# -eq 0 ] || printf '%s\n' "$@" | grep -qx "jurassic"; then
  PH_QUIET=1 nice -n 19 "$TMP/ph" -jurassic -thumb -shottick 40 -shot "$ROOT/assets/thumbs/jurassic.png" >/dev/null 2>&1 || true
  echo "island jurassic"
fi
