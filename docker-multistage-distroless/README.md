# PoC : images standard / multi-stage / distroless / scratch

> **Impact des stratégies de construction d'images conteneurs (standard, multi-stage, distroless, scratch)
> sur la taille, la surface d'attaque et le temps de déploiement d'une application Go compilée statiquement.**

Tout s'exécute **en local** (Docker + quelques outils open source). Aucun cloud requis.

---

## 1. Principe expérimental

| Élément | Choix | Pourquoi |
|---|---|---|
| Application | API Go en stdlib pure (`app/main.go`) | Même source et **même commande de build** dans les 4 images : seule l'*emballage* varie |
| Variable étudiée | Stratégie d'image (4 niveaux) | `standard` → `multistage` → `distroless` → `scratch` |
| Métriques | Taille, surface d'attaque, démarrage (warm **et** cold), compromis fonctionnels | Le démarrage « warm » est quasi indépendant de la taille ; la vraie différence se voit au *pull* |

Les 4 variantes :

| Variante | Base d'exécution | Contenu |
|---|---|---|
| `standard` | `golang:1.23` (Debian complète) | toolchain + sources + binaire |
| `multistage` | `alpine:3.20` | binaire + userland Alpine (busybox, apk) |
| `distroless` | `gcr.io/distroless/static-debian12:nonroot` | binaire + CA + tzdata + non-root, **sans shell** |
| `scratch` | `scratch` | binaire + certificats CA uniquement |

L'app expose `/health`, `/whoami` (uid), `/tz` (fuseau `Africa/Lome` → exige tzdata) et `/outbound`
(HTTPS sortant → exige les certificats CA). Ces endpoints servent à **prouver les compromis**, pas seulement les gains.

## 2. Arborescence

```
poc-distroless/
├── README.md                    <- ce fichier
├── Makefile                     <- raccourcis (make all, make build, ...)
├── app/
│   ├── main.go                  <- l'application de test (stdlib uniquement)
│   ├── go.mod
│   └── .dockerignore
├── dockerfiles/
│   ├── Dockerfile.standard
│   ├── Dockerfile.multistage
│   ├── Dockerfile.distroless
│   └── Dockerfile.scratch
├── scripts/
│   ├── lib.sh                   <- fonctions communes
│   ├── 00_check_tools.sh        <- prérequis + versions (reproductibilité)
│   ├── 01_build.sh              <- build des 4 images
│   ├── 02_size.sh               <- tailles disque / compressée / couches
│   ├── 03_security.sh           <- Trivy, Grype, Syft, contenu du FS, shell, user
│   ├── 04_startup_warm.sh       <- démarrage image en cache (30 itérations intercalées)
│   ├── 05_startup_cold.sh       <- registre local + débit limité + pull + run
│   ├── 06_report.sh             <- agrège les CSV (shell + awk) -> summary.md
│   ├── 07_functional.sh         <- tests /health /whoami /tz /outbound
│   └── run_all.sh               <- enchaîne tout
├── results/                     <- CSV, JSON, logs, summary.md (générés)
└── docs/
    └── RESULTATS_ATTENDUS.md    <- hypothèses, ordres de grandeur, grille de lecture
```

## 3. Prérequis (poste Linux de préférence)

```bash
# Docker Engine (BuildKit activé par défaut) : https://docs.docker.com/engine/install/
sudo apt install -y jq curl iproute2     # awk est présent par défaut (mawk/gawk/busybox : tous OK)

# Scanners / SBOM (installation locale, sans compte)
curl -sfL  https://raw.githubusercontent.com/aquasecurity/trivy/main/contrib/install.sh | sudo sh -s -- -b /usr/local/bin
curl -sSfL https://raw.githubusercontent.com/anchore/grype/main/install.sh              | sudo sh -s -- -b /usr/local/bin
curl -sSfL https://raw.githubusercontent.com/anchore/syft/main/install.sh               | sudo sh -s -- -b /usr/local/bin

# Optionnel : analyse interactive des couches
#   https://github.com/wagoodman/dive
```

> **macOS / Windows (Docker Desktop)** : tout fonctionne sauf la limitation de débit `tc` (le démon tourne dans
> une VM). Le script la désactive automatiquement ; le rapport donne alors un temps de pull **théorique**
> (`taille compressée / débit`). Les temps warm seront plus élevés et plus bruités (VM).

## 4. Exécution

### Tout d'un coup
```bash
cd poc-distroless
make all            # ≈ 10-15 min (le cold start de l'image standard est le plus long)
# ou : ./scripts/run_all.sh
cat results/summary.md
```

### Étape par étape (recommandé pour comprendre)

```bash
make check        # 0. prérequis + versions -> results/environment.txt
make build        # 1. build des 4 images
make size         # 2. tailles
make security     # 3. CVE, paquets, shell, user
make functional   # 4. ce qui marche / casse selon l'image
make warm         # 5. démarrage à chaud (RUNS=30 par défaut)
make cold         # 6. démarrage à froid (registre local + tc, sudo demandé)
make report       # 7. summary.md (tableaux + stats + graphes ASCII)
```

Variables utiles :

| Variable | Défaut | Effet |
|---|---|---|
| `RUNS` | 30 | itérations du test warm |
| `COLD_RUNS` | 3 | itérations du test cold |
| `THROTTLE` | `50mbit` | débit du registre ; `THROTTLE=""` pour désactiver |
| `BANDWIDTH_MBIT` | 50 | débit utilisé pour le pull théorique dans le rapport |
| `NO_CACHE` | vide | `NO_CACHE=--no-cache` pour un build à froid |
| `BUILD_ARGS` | vide | ex. `BUILD_ARGS="--build-arg GO_VERSION=1.24"` si un tag n'existe plus |
| `PORT` | 18080 | port hôte utilisé pour les tests |
| `OUTBOUND_URL` | `https://example.com` | cible du test HTTPS sortant (hors-ligne ⇒ `FAIL` normal) |

### Équivalent manuel (sans les scripts)

```bash
# Build
docker build -f dockerfiles/Dockerfile.scratch -t poc-app:scratch app/

# Taille
docker images poc-app --format 'table {{.Tag}}\t{{.Size}}'
docker history poc-app:scratch
docker save poc-app:scratch | gzip -c | wc -c          # ≈ taille de pull

# Sécurité
trivy image --severity HIGH,CRITICAL poc-app:scratch
grype poc-app:scratch
syft poc-app:scratch
docker run --rm --entrypoint sh poc-app:scratch -c true  # échoue : pas de shell

# Démarrage
docker run -d --rm -p 8080:8080 --name t poc-app:scratch
curl -s localhost:8080/health ; curl -s localhost:8080/whoami ; curl -s localhost:8080/tz
docker rm -f t
```

## 5. Ce que mesure chaque script

| Script | Métrique | Fichier produit |
|---|---|---|
| `02_size.sh` | taille disque, taille compressée, nb de couches | `size.csv`, `history_*.txt` |
| `03_security.sh` | CVE par sévérité (Trivy), total Grype, nb de paquets (Syft), nb de fichiers / exécutables, shell ? gestionnaire de paquets ? curl/wget ? utilisateur par défaut | `security.csv`, `trivy_*.json`, `grype_*.json`, `syft_*.json`, `files_*.txt` |
| `07_functional.sh` | `/health`, uid, tzdata, CA | `functional.csv` |
| `04_startup_warm.sh` | `docker run` → premier `/health` OK, image en cache | `startup_warm.csv` |
| `05_startup_cold.sh` | `docker pull` (registre local limité en débit) + run → `/health` OK ; taille compressée exacte (manifeste) | `startup_cold.csv`, `compressed_registry.csv` |
| `06_report.sh` | Q1, médiane, Q3, moyenne, écart-type, P95, timeouts ; tableaux Markdown + graphes ASCII (awk POSIX, sans dépendance) | `summary.md` |

## 6. Débogage d'images sans shell (le « coût caché »)

```bash
# Conteneur compagnon partageant PID + réseau (fonctionne avec n'importe quelle image)
docker run -d --name app poc-app:scratch
docker run -it --rm --pid=container:app --net=container:app nicolaka/netshoot

# Variante distroless avec busybox : tag :debug
#   gcr.io/distroless/static-debian12:debug-nonroot  (shell: sh)

# Docker récent : docker debug app
# Kubernetes : kubectl debug -it <pod> --image=busybox --target=<conteneur>
```

## 7. Dépannage

| Symptôme | Piste |
|---|---|
| `manifest unknown` au build | tag de base retiré : `BUILD_ARGS="--build-arg GO_VERSION=1.24"` (ou `ALPINE_VERSION`, `DISTROLESS_IMAGE`) |
| `port is already allocated` | `PORT=18081 make warm` |
| Cold start sans écart entre variantes | pas de `tc` actif (Docker Desktop) ou blobs encore en cache (store containerd) : vérifier `results/throttle.txt` et utiliser le pull théorique |
| `.Size` incohérent d'une machine à l'autre | le *store* d'images (overlay2 vs containerd) change la définition : garder le même pour toute la campagne et noter `docker info` |
| `tc: command not found` | `sudo apt install iproute2` |
| Reste de `tc` après un Ctrl-C | `sudo tc qdisc del dev lo root` |
| Trivy lent au premier lancement | téléchargement de la base de vulnérabilités (une fois) |

## 8. Nettoyage

```bash
make clean   # supprime registre, images poc-app et résultats
```

## 9. Pistes d'extension

- **Rust** : même app, cible `x86_64-unknown-linux-musl`, puis comparer au binaire Go.
- **`-ldflags` / UPX** : effet de la compression du binaire sur taille vs temps de démarrage.
- **Alpine + `USER`** : décommenter `USER 65534` dans `Dockerfile.multistage` pour isoler l'effet « non-root ».
- **Images signées / SBOM attaché** : `cosign` + `syft` (hors périmètre du PoC).
- **Épinglage par digest** (`FROM image@sha256:...`) pour une reproductibilité totale.

## 10. À propos du rapport (`06_report.sh`)

- 100 % **shell + awk POSIX** : aucune dépendance Python, compatible `mawk` (Ubuntu/Debian), `gawk`, `busybox`, awk BSD/macOS.
- Les graphes sont des **barres ASCII** dans `summary.md`. Pour des courbes « publiables », importe les CSV de
  `results/` dans un tableur (LibreOffice, Excel) ou dans `gnuplot` : les fichiers `startup_warm.csv`,
  `startup_cold.csv`, `size.csv` et `security.csv` sont directement exploitables.
- Percentiles calculés par interpolation linéaire ; les timeouts (`-1`) sont comptés à part et exclus des statistiques.
