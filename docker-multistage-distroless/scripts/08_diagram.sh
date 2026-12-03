#!/usr/bin/env bash
# Génère le visuel LinkedIn/README à partir des VRAIS résultats (results/*.csv).
# Sorties : docs/assets/poc-diagram.svg  (+ .png si un convertisseur est disponible)
#   REPO_URL=github.com/mon-compte/poc-distroless   texte affiché en pied de visuel
#   PREVIEW=1       -> écrit preview-example.* avec un bandeau "valeurs illustratives"
#   BANDWIDTH_MBIT  -> débit affiché (défaut 50)
source "$(dirname "$0")/lib.sh"

ASSETS="$ROOT/docs/assets"
TEMPLATE="$ASSETS/diagram.template.svg"
REPO="${REPO_URL:-github.com/votre-compte/poc-distroless}"
BW="${BANDWIDTH_MBIT:-50}"
PREVIEW="${PREVIEW:-}"
base="poc-diagram"; [[ -n "$PREVIEW" ]] && base="preview-example"

[[ -f "$TEMPLATE" ]] || die "Template introuvable : $TEMPLATE"
files=()
for f in size compressed_registry security startup_cold startup_warm; do
  [[ -f "$RESULTS/$f.csv" ]] && files+=("$RESULTS/$f.csv")
done
(( ${#files[@]} > 0 )) || die "Aucun CSV dans results/ : lance d'abord make all"

sedscript="$(mktemp)"; trap 'rm -f "$sedscript"' EXIT

awk -F, -v repo="$REPO" -v bw="$BW" -v prev="$PREVIEW" '
function fr1(x,  s) { s = sprintf("%.1f", x); sub(/\./, ",", s); return s }
function hmo(n,  m) {                       # Mo décimaux (comme docker images)
  m = n / 1e6
  if (m >= 10) return sprintf("%.0f Mo", m)
  return fr1(m) " Mo"
}
function hsec(ms,  s) { s = ms / 1000; return (s >= 10) ? sprintf("%.0f s", s) : fr1(s) " s" }
function isort(a, n,   i, j, t) {
  for (i = 2; i <= n; i++) { t = a[i]; j = i - 1
    while (j >= 1 && a[j] > t) { a[j+1] = a[j]; j-- }
    a[j+1] = t }
}
function med(a, n,   m) { isort(a, n); m = int((n + 1) / 2); return (n % 2) ? a[m] : (a[m] + a[m+1]) / 2 }
function medT(v,   i, n, k) { for (k in tmp) delete tmp[k]; n = tc[v]; for (i = 1; i <= n; i++) tmp[i] = T[v, i]; return med(tmp, n) }
function medW(v,   i, n, k) { for (k in tmp) delete tmp[k]; n = wc[v]; for (i = 1; i <= n; i++) tmp[i] = W[v, i]; return med(tmp, n) }
function out(k, v) { printf "%s\t%s\n", k, v }
function chip(prefix, k, risk, known) {
  if (!known)      { out(prefix "_BG_" k, "#334155"); out(prefix "_FG_" k, "#CBD5E1") }
  else if (risk)   { out(prefix "_BG_" k, "#7F1D1D"); out(prefix "_FG_" k, "#FCA5A5") }
  else             { out(prefix "_BG_" k, "#064E3B"); out(prefix "_FG_" k, "#6EE7B7") }
}

BEGIN { split("standard multistage distroless scratch", ord, " ") }
FNR == 1 { next }
FILENAME ~ /size\.csv$/                { disk[$1] = $2 + 0; comp[$1] = $3 + 0 }
FILENAME ~ /compressed_registry\.csv$/ { if ($2 + 0 > 0) reg[$1] = $2 + 0 }
FILENAME ~ /security\.csv$/            { cve[$1] = ($2 + 0) + ($3 + 0); hasshell[$1] = $11; user[$1] = $14 }
FILENAME ~ /startup_cold\.csv$/        { tc[$1]++; T[$1, tc[$1]] = $5 + 0 }
FILENAME ~ /startup_warm\.csv$/        { if ($3 + 0 >= 0) { wc[$1]++; W[$1, wc[$1]] = $3 + 0 } }

END {
  out("REPO", repo); out("BW", bw)
  out("PREVIEW", (prev != "") ? "APERÇU · valeurs illustratives" : "")
  for (k = 1; k <= 4; k++) {
    v = ord[k]
    # taille
    if (v in disk) {
      out("SIZE_" k, hmo(disk[v]))
      c = (v in reg) ? reg[v] : comp[v]
      out("PULL_" k, "pull : " hmo(c))
    } else { out("SIZE_" k, "n/a"); out("PULL_" k, "") }
    # facteur de réduction
    if (k > 1 && (v in disk) && ("standard" in disk) && disk[v] > 0) {
      f = disk["standard"] / disk[v]
      out("FACT_" k, (f >= 10) ? sprintf("÷%.0f", f) : "÷" fr1(f))
    } else out("FACT_" k, "n/a")
    # CVE
    out("CVE_" k, (v in cve) ? cve[v] : "n/a")
    # cold start (médiane du total)
    if (tc[v] > 0) { ct[v] = medT(v); out("COLD_" k, hsec(ct[v])) } else out("COLD_" k, "n/a")
    # pastilles
    known = (v in hasshell)
    risk = (hasshell[v] == "yes")
    out("SHELL_TXT_" k, !known ? "shell ?" : (risk ? "shell" : "sans shell"))
    chip("SHELL", k, risk, known)
    risku = (user[v] == "root" || user[v] == "")
    out("USER_TXT_" k, !known ? "user ?" : (risku ? "root" : "non-root"))
    chip("USER", k, risku, known)
  }
  # Enseignements calculés
  maxpc = -1
  if (wc["standard"] > 0) {
    base = medW("standard")
    for (k = 2; k <= 4; k++) {
      v = ord[k]; if (wc[v] > 0 && base > 0) { d = (medW(v) - base) / base * 100; if (d < 0) d = -d; if (d > maxpc) maxpc = d }
    }
  }
  out("WARM_LINE", (maxpc >= 0) ? "Démarrage à chaud : écart max de " fr1(maxpc) " % entre variantes" : "Démarrage à chaud : n/a")
  if (ct["standard"] > 0 && ct["scratch"] > 0) {
    g = ct["standard"] / ct["scratch"]
    out("COLD_LINE", "Démarrage à froid : ×" ((g >= 10) ? sprintf("%.0f", g) : fr1(g)) " plus rapide (scratch vs standard)")
  } else out("COLD_LINE", "Démarrage à froid : n/a (lancer make cold)")
}' "${files[@]}" | awk -F'\t' '{ printf "s|{{%s}}|%s|g\n", $1, $2 }' > "$sedscript"

sed -f "$sedscript" "$TEMPLATE" > "$ASSETS/$base.svg"
if grep -q '{{' "$ASSETS/$base.svg"; then warn "Des jetons {{...}} n'ont pas été remplacés :"; grep -o '{{[A-Z_0-9]*}}' "$ASSETS/$base.svg" | sort -u >&2; fi
log "SVG -> docs/assets/$base.svg"

# --- Conversion PNG (2160 px de large = 2x, net sur mobile ; LinkedIn n'accepte pas le SVG) ---
svg="$ASSETS/$base.svg"; png="$ASSETS/$base.png"
if   command -v rsvg-convert >/dev/null 2>&1; then rsvg-convert -w 2160 -o "$png" "$svg"
elif command -v inkscape     >/dev/null 2>&1; then inkscape "$svg" -o "$png" -w 2160 >/dev/null 2>&1
elif python3 -c 'import cairosvg' >/dev/null 2>&1; then python3 -c "import cairosvg; cairosvg.svg2png(url='$svg', write_to='$png', output_width=2160)"
elif command -v magick       >/dev/null 2>&1; then magick -background none -density 192 "$svg" -resize 2160x "$png"
else warn "Aucun convertisseur SVG->PNG (apt install librsvg2-bin). Ouvre le SVG dans un navigateur et exporte en PNG."; exit 0
fi
log "PNG -> docs/assets/$base.png"
