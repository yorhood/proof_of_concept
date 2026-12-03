# Résultats du PoC : images standard / multi-stage / distroless / scratch

## Environnement

```
date: 2026-12-01T15:07:49Z
os: Linux 6.6.87.2-microsoft-standard-WSL2 x86_64
cpu: 12th Gen Intel(R) Core(TM) i5-12450H
docker: 29.1.3
storage: overlayfs / snapshotter=io.containerd.snapshotter.v1
trivy: Version: 0.77.0
grype: Version:             0.122.1
syft: Version:       1.57.2
```

## 1. Taille

| Variante | Disque (décompressée) | Réduction vs standard | Compressée (pull) | Couches | Pull théorique @ 50 Mbit/s |
|---|---|---|---|---|---|
| standard | 933.1 Mo | x1.0 | 329.1 Mo | 10 | 52.6 s |
| multistage | 14.1 Mo | x66.1 | 6.3 Mo | 2 | 1.0 s |
| distroless | 8.4 Mo | x110.8 | 3.4 Mo | 13 | 0.5 s |
| scratch | 6.5 Mo | x142.8 | 2.8 Mo | 2 | 0.5 s |

Taille sur disque :
```
standard    ████████████████████████████████████████ 933.1 Mo
multistage  █ 14.1 Mo
distroless  █ 8.4 Mo
scratch     █ 6.5 Mo
```

Taille compressée (pull) :
```
standard    ████████████████████████████████████████ 329.1 Mo
multistage  █ 6.3 Mo
distroless  █ 3.4 Mo
scratch     █ 2.8 Mo
```

## 2. Surface d'attaque

| variant | trivy_critical | trivy_high | trivy_medium | trivy_low | trivy_total | grype_total | syft_packages | fs_files | fs_executables | has_shell | has_pkg_manager | has_net_tools | default_user |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| standard | 17 | 582 | 3673 | 1667 | 6647 | 1743 | 229 | 36951 | 790 | yes | yes | yes | root |
| multistage | 0 | 6 | 10 | 1 | 17 | 17 | 16 | 523 | 23 | yes | yes | yes | root |
| distroless | 0 | 4 | 10 | 1 | 19 | 11 | 7 | 1444 | 6 | no | no | no | 65532 |
| scratch | 0 | 4 | 10 | 1 | 15 | 11 | 2 | 16 | 2 | no | no | no | 65534:65534 |

> Un scanner à 0 CVE ne signifie pas « sûr » : il ne voit que ce qu'il sait inventorier.
> Les CVE de la stdlib Go (compilée dans le binaire) sont communes aux 4 variantes.

## 3. Tests fonctionnels

| variant | health | uid | tz | outbound |
|---|---|---|---|---|
| standard | OK | 0 | OK | OK |
| multistage | OK | 0 | FAIL | OK |
| distroless | OK | 65532 | OK | OK |
| scratch | OK | 65534 | FAIL | OK |

## 4. Warm start (image en cache), en ms

| Variante | N | Timeouts | Q1 | Médiane | Q3 | Moyenne | Écart-type | P95 | Min | Max | Δ médiane vs standard |
|---|---|---|---|---|---|---|---|---|---|---|---|
| standard | 30 | 0 | 348 | 414 | 496 | 518 | 497 | 625 | 319 | 3103 | +0 ms (+0.0 %) |
| multistage | 30 | 0 | 325 | 429 | 481 | 415 | 85 | 516 | 280 | 548 | +14 ms (+3.5 %) |
| distroless | 30 | 0 | 327 | 414 | 481 | 419 | 92 | 543 | 297 | 622 | -1 ms (-0.2 %) |
| scratch | 30 | 0 | 328 | 402 | 464 | 499 | 494 | 655 | 276 | 3064 | -12 ms (-3.0 %) |

Médiane :
```
standard    ███████████████████████████████████████ 414 ms
multistage  ████████████████████████████████████████ 429 ms
distroless  ███████████████████████████████████████ 414 ms
scratch     █████████████████████████████████████ 402 ms
```

Écart maximal entre médianes : 3.5 % : pas de différence notable (hypothèse H3 plausible).
Percentiles par interpolation linéaire ; les timeouts (-1) sont exclus des statistiques.

## 5. Cold start (pull + run), en ms — débit limité : 50 Mbit/s (effectif ≈ 37 Mbit/s)

| Variante | N | Pull (médiane) | Démarrage (médiane) | Total (médiane) | Écart-type total | Gain total vs standard |
|---|---|---|---|---|---|---|
| standard | 3 | 70524 | 1031 | 71534 | 2158 | x1.0 |
| multistage | 3 | 2601 | 622 | 3233 | 192 | x22.1 |
| distroless | 3 | 2523 | 595 | 3135 | 11 | x22.8 |
| scratch | 3 | 2629 | 590 | 3196 | 272 | x22.4 |

Temps total médian :
```
standard    ████████████████████████████████████████ 71.5 s
multistage  ██ 3.2 s
distroless  ██ 3.1 s
scratch     ██ 3.2 s
```

