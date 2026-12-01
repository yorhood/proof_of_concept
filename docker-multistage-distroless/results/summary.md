# Résultats du PoC : images standard / multi-stage / distroless / scratch

## Environnement

```
date: 2026-12-01T11:45:55Z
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
| standard | 308.9 Mo | x1.0 | 308.9 Mo | 10 | 51.8 s |
| multistage | 5.9 Mo | x52.7 | 5.9 Mo | 2 | 1.0 s |
| distroless | 3.1 Mo | x100.1 | 3.1 Mo | 13 | 0.5 s |
| scratch | 2.5 Mo | x122.6 | 2.5 Mo | 2 | 0.4 s |

Taille sur disque :
```
standard    ████████████████████████████████████████ 308.9 Mo
multistage  █ 5.9 Mo
distroless  █ 3.1 Mo
scratch     █ 2.5 Mo
```

Taille compressée (pull) :
```
standard    ████████████████████████████████████████ 308.9 Mo
multistage  █ 5.9 Mo
distroless  █ 3.1 Mo
scratch     █ 2.5 Mo
```

## 2. Surface d'attaque

| variant | trivy_critical | trivy_high | trivy_medium | trivy_low | trivy_total | grype_total | syft_packages | fs_files | fs_executables | has_shell | has_pkg_manager | has_net_tools | default_user |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| standard | 47 | 1646 | 6222 | 1963 | 10440 | 2085 | 249 | 34132 | 890 | yes | yes | yes | root |
| multistage | 1 | 27 | 31 | 3 | 62 | 42 | 16 | 523 | 27 | yes | yes | yes | root |
| distroless | 1 | 25 | 31 | 3 | 64 | 36 | 7 | 1444 | 10 | no | no | no | 65532 |
| scratch | 1 | 25 | 31 | 3 | 60 | 36 | 2 | 16 | 6 | no | no | no | 65534:65534 |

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
| standard | 30 | 0 | 386 | 430 | 578 | 475 | 108 | 626 | 355 | 764 | +0 ms (+0.0 %) |
| multistage | 30 | 0 | 366 | 434 | 549 | 543 | 486 | 622 | 348 | 3068 | +4 ms (+0.9 %) |
| distroless | 29 | 1 | 365 | 406 | 555 | 543 | 523 | 615 | 349 | 3222 | -24 ms (-5.6 %) |
| scratch | 30 | 0 | 365 | 392 | 534 | 437 | 90 | 576 | 342 | 606 | -38 ms (-8.8 %) |

Médiane :
```
standard    ████████████████████████████████████████ 430 ms
multistage  ████████████████████████████████████████ 434 ms
distroless  █████████████████████████████████████ 406 ms
scratch     ████████████████████████████████████ 392 ms
```

Écart maximal entre médianes : 8.8 % : pas de différence notable (hypothèse H3 plausible).
Percentiles par interpolation linéaire ; les timeouts (-1) sont exclus des statistiques.

## 5. Cold start (pull + run), en ms — débit limité : 50mbit

| Variante | N | Pull (médiane) | Démarrage (médiane) | Total (médiane) | Écart-type total | Gain total vs standard |
|---|---|---|---|---|---|---|
| standard | 3 | 2509 | 535 | 3016 | 293 | x1.0 |
| multistage | 3 | 2376 | 430 | 2806 | 281 | x1.1 |
| distroless | 3 | 3554 | 518 | 4011 | 1966 | x0.8 |
| scratch | 3 | 2399 | 455 | 2834 | 203 | x1.1 |

Temps total médian :
```
standard    ██████████████████████████████ 3.0 s
multistage  ████████████████████████████ 2.8 s
distroless  ████████████████████████████████████████ 4.0 s
scratch     ████████████████████████████ 2.8 s
```

