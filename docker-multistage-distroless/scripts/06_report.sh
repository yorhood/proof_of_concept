#!/usr/bin/env bash
# Agrège results/*.csv -> results/summary.md (tableaux, statistiques, graphes ASCII).
# 100 % shell + awk POSIX (pas d'extensions gawk : compatible mawk / busybox / BSD awk).
#   BANDWIDTH_MBIT=50  débit utilisé pour le temps de pull théorique
source "$(dirname "$0")/lib.sh"
BW="${BANDWIDTH_MBIT:-50}"
OUT="$RESULTS/summary.md"
BARW="${BARW:-40}"

# ---------------------------------------------------------------------------
# Bibliothèque awk commune (stats + format). Aucun apostrophe dans ce bloc.
# ---------------------------------------------------------------------------
AWKLIB='
function human(n,   u,i) {
  split("o Ko Mo Go", u, " "); i = 1
  while (n >= 1000 && i < 4) { n /= 1000; i++ }
  return (i == 1) ? sprintf("%d o", n) : sprintf("%.1f %s", n, u[i])
}
function isort(a, n,   i, j, t) {
  for (i = 2; i <= n; i++) { t = a[i]; j = i - 1
    while (j >= 1 && a[j] > t) { a[j+1] = a[j]; j-- }
    a[j+1] = t }
}
function pct(a, n, p,   pos, lo, fr) {   # percentile, interpolation lineaire (a trie, base 1)
  if (n == 0) return 0
  pos = (n - 1) * p + 1; lo = int(pos); fr = pos - lo
  if (lo >= n) return a[n]
  return a[lo] + fr * (a[lo+1] - a[lo])
}
function mean(a, n,   i, s) { s = 0; for (i = 1; i <= n; i++) s += a[i]; return n ? s / n : 0 }
function sd(a, n,   i, m, s, d) {
  if (n < 2) return 0
  m = mean(a, n); s = 0
  for (i = 1; i <= n; i++) { d = a[i] - m; s += d * d }
  return sqrt(s / (n - 1))
}
function bar(x, max, w,   n, s, i) {
  if (max <= 0) return ""
  n = int(x / max * w + 0.5); if (n < 1 && x > 0) n = 1
  s = ""; for (i = 0; i < n; i++) s = s "█"
  return s
}
'

# Convertit un CSV quelconque en tableau Markdown
csv_md() {
  awk -F, '
    NR == 1 { printf "|"; for (i = 1; i <= NF; i++) printf " %s |", $i
              printf "\n|"; for (i = 1; i <= NF; i++) printf "---|"; printf "\n"; next }
    { printf "|"; for (i = 1; i <= NF; i++) printf " %s |", $i; printf "\n" }' "$1"
}

# ---------------------------------------------------------------------------
{
  echo "# Résultats du PoC : images standard / multi-stage / distroless / scratch"
  echo
  if [[ -f "$RESULTS/environment.txt" ]]; then
    echo "## Environnement"; echo; echo '```'; cat "$RESULTS/environment.txt"; echo '```'; echo
  fi

  # ---------- 1. Taille ----------
  if [[ -f "$RESULTS/size.csv" ]]; then
    files=("$RESULTS/size.csv")
    [[ -f "$RESULTS/compressed_registry.csv" ]] && files+=("$RESULTS/compressed_registry.csv")
    echo "## 1. Taille"; echo
    awk -F, -v bw="$BW" -v bw_bar="$BARW" "$AWKLIB"'
      FNR == 1 { next }
      FILENAME ~ /compressed_registry/ { if ($2 + 0 > 0) reg[$1] = $2 + 0; next }
      { n++; v[n] = $1; disk[$1] = $2 + 0; comp[$1] = $3 + 0; lay[$1] = $4 }
      END {
        printf "| Variante | Disque (décompressée) | Réduction vs %s | Compressée (pull) | Couches | Pull théorique @ %s Mbit/s |\n", v[1], bw
        print "|---|---|---|---|---|---|"
        for (i = 1; i <= n; i++) {
          x = v[i]; c = (x in reg) ? reg[x] : comp[x]; cc[x] = c
          if (disk[x] > maxd) maxd = disk[x]
          if (c > maxc) maxc = c
          printf "| %s | %s | x%.1f | %s | %s | %.1f s |\n", x, human(disk[x]), disk[v[1]] / disk[x], human(c), lay[x], c * 8 / (bw * 1e6)
        }
        print ""; print "Taille sur disque :"; print "```"
        for (i = 1; i <= n; i++) printf "%-11s %s %s\n", v[i], bar(disk[v[i]], maxd, bw_bar), human(disk[v[i]])
        print "```"; print ""; print "Taille compressée (pull) :"; print "```"
        for (i = 1; i <= n; i++) printf "%-11s %s %s\n", v[i], bar(cc[v[i]], maxc, bw_bar), human(cc[v[i]])
        print "```"
      }' "${files[@]}"
    echo
  fi

  # ---------- 2. Sécurité ----------
  if [[ -f "$RESULTS/security.csv" ]]; then
    echo "## 2. Surface d'attaque"; echo
    csv_md "$RESULTS/security.csv"
    echo
    echo "> Un scanner à 0 CVE ne signifie pas « sûr » : il ne voit que ce qu'il sait inventorier."
    echo "> Les CVE de la stdlib Go (compilée dans le binaire) sont communes aux 4 variantes."
    echo
  fi

  # ---------- 3. Fonctionnel ----------
  if [[ -f "$RESULTS/functional.csv" ]]; then
    echo "## 3. Tests fonctionnels"; echo
    csv_md "$RESULTS/functional.csv"
    echo
  fi

  # ---------- 4. Warm start ----------
  if [[ -f "$RESULTS/startup_warm.csv" ]]; then
    echo "## 4. Warm start (image en cache), en ms"; echo
    awk -F, -v bw_bar="$BARW" "$AWKLIB"'
      FNR == 1 { next }
      { if (!($1 in seen)) { seen[$1] = 1; nv++; v[nv] = $1 }
        if ($3 + 0 < 0) to[$1]++; else { c[$1]++; x[$1, c[$1]] = $3 + 0 } }
      END {
        printf "| Variante | N | Timeouts | Q1 | Médiane | Q3 | Moyenne | Écart-type | P95 | Min | Max | Δ médiane vs %s |\n", v[1]
        print "|---|---|---|---|---|---|---|---|---|---|---|---|"
        for (i = 1; i <= nv; i++) {
          var = v[i]; n = c[var] + 0
          if (n == 0) { printf "| %s | 0 | %d | n/a | n/a | n/a | n/a | n/a | n/a | n/a | n/a | n/a |\n", var, to[var]; continue }
          for (k in tmp) delete tmp[k]
          for (j = 1; j <= n; j++) tmp[j] = x[var, j]
          isort(tmp, n)
          med[var] = pct(tmp, n, 0.5)
          if (!hb) { base = med[var]; hb = 1 }
          d = med[var] - base; pc = (base > 0) ? d / base * 100 : 0
          ad = (pc < 0) ? -pc : pc; if (ad > maxpc) maxpc = ad
          if (med[var] > maxmed) maxmed = med[var]
          printf "| %s | %d | %d | %.0f | %.0f | %.0f | %.0f | %.0f | %.0f | %.0f | %.0f | %+.0f ms (%+.1f %%) |\n", \
            var, n, to[var], pct(tmp, n, 0.25), med[var], pct(tmp, n, 0.75), mean(tmp, n), sd(tmp, n), pct(tmp, n, 0.95), tmp[1], tmp[n], d, pc
        }
        print ""; print "Médiane :"; print "```"
        for (i = 1; i <= nv; i++) if (v[i] in med) printf "%-11s %s %.0f ms\n", v[i], bar(med[v[i]], maxmed, bw_bar), med[v[i]]
        print "```"; print ""
        printf "Écart maximal entre médianes : %.1f %%", maxpc
        if (maxpc < 10) print " : pas de différence notable (hypothèse H3 plausible)."
        else print " : écart notable, à examiner (bruit machine ? charge de fond ?)."
        print "Percentiles par interpolation linéaire ; les timeouts (-1) sont exclus des statistiques."
      }' "$RESULTS/startup_warm.csv"
    echo
  fi

  # ---------- 5. Cold start ----------
  if [[ -f "$RESULTS/startup_cold.csv" ]]; then
    thr=""; [[ -f "$RESULTS/throttle.txt" ]] && thr="$(tr -d '\n' < "$RESULTS/throttle.txt")"
    echo "## 5. Cold start (pull + run), en ms — débit limité : ${thr:-NON (aucune limitation)}"; echo
    awk -F, -v bw_bar="$BARW" "$AWKLIB"'
      function load(var, col,   i, n, k) {
        for (k in tmp) delete tmp[k]
        n = c[var]
        for (i = 1; i <= n; i++) tmp[i] = (col == 1) ? P[var, i] : (col == 2) ? S[var, i] : T[var, i]
        isort(tmp, n); return n
      }
      FNR == 1 { next }
      { if (!($1 in seen)) { seen[$1] = 1; nv++; v[nv] = $1 }
        c[$1]++; P[$1, c[$1]] = $3 + 0; S[$1, c[$1]] = $4 + 0; T[$1, c[$1]] = $5 + 0 }
      END {
        printf "| Variante | N | Pull (médiane) | Démarrage (médiane) | Total (médiane) | Écart-type total | Gain total vs %s |\n", v[1]
        print "|---|---|---|---|---|---|---|"
        for (i = 1; i <= nv; i++) {
          var = v[i]
          n = load(var, 1); mp = pct(tmp, n, 0.5)
          n = load(var, 2); ms = pct(tmp, n, 0.5)
          n = load(var, 3); mt = pct(tmp, n, 0.5); sdt = sd(tmp, n)
          tot[var] = mt; if (mt > maxt) maxt = mt
          if (i == 1) base = mt
          printf "| %s | %d | %.0f | %.0f | %.0f | %.0f | x%.1f |\n", var, n, mp, ms, mt, sdt, (mt > 0) ? base / mt : 0
        }
        print ""; print "Temps total médian :"; print "```"
        for (i = 1; i <= nv; i++) printf "%-11s %s %.1f s\n", v[i], bar(tot[v[i]], maxt, bw_bar), tot[v[i]] / 1000
        print "```"
      }' "$RESULTS/startup_cold.csv"
    echo
  fi
} > "$OUT"

log "-> results/summary.md"
