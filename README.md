# 🍒 Cherry Cherry

> **Assistant TUI professionnel pour cherry-picker vos commits GitLab**

Interface interactive moderne en ligne de commande pour rechercher et gérer facilement vos cherry-picks GitLab.

```
 ██████╗██╗  ██╗███████╗██████╗ ██████╗ ██╗   ██╗
██╔════╝██║  ██║██╔════╝██╔══██╗██╔══██╗╚██╗ ██╔╝
██║     ███████║█████╗  ██████╔╝██████╔╝ ╚████╔╝
██║     ██╔══██║██╔══╝  ██╔══██╗██╔══██╗  ╚██╔╝
╚██████╗██║  ██║███████╗██║  ██║██║  ██║   ██║
 ╚═════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚═╝  ╚═╝   ╚═╝

 ██████╗██╗  ██╗███████╗██████╗ ██████╗ ██╗   ██╗
██╔════╝██║  ██║██╔════╝██╔══██╗██╔══██╗╚██╗ ██╔╝
██║     ███████║█████╗  ██████╔╝██████╔╝ ╚████╔╝
██║     ██╔══██║██╔══╝  ██╔══██╗██╔══██╗  ╚██╔╝
╚██████╗██║  ██║███████╗██║  ██║██║  ██║   ██║
 ╚═════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚═╝  ╚═╝   ╚═╝
```

## ✨ Fonctionnalités

- 🎯 **Recherche par ticket** - Trouve automatiquement tous les commits associés
- 📋 **Interface moderne** - TUI élégante avec couleurs adaptatives
- 🔄 **Tri flexible** - Chronologique ou regroupé par ticket
- 💎 **Design professionnel** - Compatible tous terminaux (clair/foncé)
- ⚡ **Performance** - Rapide et léger (binaire unique)
- 🔒 **Sécurisé** - Configuration locale dans `.env`
- 🌍 **Multi-plateforme** - Linux, macOS, Windows

## 🚀 Installation rapide (3 secondes)

### Installation automatique (recommandé)

```bash
git clone <repository>
cd cherry-picker-gui
./install.sh
```

Le script va :
- ✅ Vérifier les dépendances (Go)
- ✅ Compiler l'application
- ✅ Installer dans `/usr/local/bin/cherry-cherry`
- ✅ Proposer de créer des alias (`cc`, `cherry`)
- ✅ Lancer la configuration

**Après installation, lancez depuis n'importe où:**

```bash
cherry           # Alias recommandé (si configuré)
cherry-cherry    # Commande complète
cc               # Alias alternatif (si configuré)
```

### Installation manuelle

```bash
# Méthode 1: Avec Makefile (recommandé)
make install

# Méthode 2: Sans installation globale
make build
./bin/cherry-picker

# Méthode 3: Compiler manuellement
go build -o cherry-cherry .
./cherry-cherry
```

### Créer les alias manuellement

Ajoutez à votre `~/.bashrc` ou `~/.zshrc`:

```bash
alias cherry='cherry-cherry'
alias cc='cherry-cherry'
```

Puis rechargez:
```bash
source ~/.bashrc   # ou ~/.zshrc
```

## Configuration

Créez un fichier `.env` avec vos credentials GitLab:

```bash
cp .env.example .env
# Éditez .env avec vos valeurs
```

Variables requises:

```bash
GITLAB_URL=https://gitlab.com
GITLAB_TOKEN=glpat-xxxxxxxxxxxx
PROJECT_ID=12345
```

Le programme charge automatiquement:
1. Le fichier `../.env` (dossier parent)
2. Le fichier `.env` (dossier local, prioritaire)

### Obtenir un token GitLab

1. GitLab → Settings → Access Tokens
2. Créer un token avec les permissions:
   - `read_api`
   - `read_repository`
3. Copier le token dans `.env`

## Utilisation

### Workflow complet

```bash
# 1. Lancer l'application
make run

# 2. Saisir le numéro de ticket
# Ex: 1234 ou PROJ-1234

# 3. L'app recherche les commits automatiquement

# 4. Sélectionner les commits avec ↑↓ et Espace

# 5. Appuyer sur Entrée pour cherry-pick

# 6. Voir les résultats en temps réel
```

### Raccourcis clavier

#### Écran de saisie
- `Entrée` : Lancer la recherche
- `Q` ou `Ctrl+C` : Quitter

#### Écran de sélection
- `↑/↓` ou `K/J` : Naviguer
- `Espace` : Sélectionner/désélectionner
- `A` : Tout sélectionner/désélectionner
- `Entrée` : Lancer le cherry-pick
- `Q` ou `Ctrl+C` : Quitter

#### Écran de résultats
- `R` : Nouveau cherry-pick
- `Q` ou `Ctrl+C` : Quitter

## Compilation avancée

### Compilation multi-plateforme

```bash
# Compiler pour Linux, macOS, Windows
make build-all

# Binaires générés dans bin/
# - cherry-picker-linux-amd64
# - cherry-picker-linux-arm64
# - cherry-picker-darwin-amd64 (macOS Intel)
# - cherry-picker-darwin-arm64 (macOS M1/M2)
# - cherry-picker-windows-amd64.exe
```

### Optimisation de taille

```bash
# Le Makefile utilise déjà -ldflags="-s -w" pour réduire la taille
# Pour aller plus loin avec UPX:
upx --best --lzma bin/cherry-picker
```

### Compilation manuelle

```bash
# Installation des dépendances
go mod download
go mod tidy

# Compilation simple
go build -o cherry-picker .

# Compilation optimisée
go build -o cherry-picker -ldflags="-s -w" .
```

## Structure du projet

```
cherry-picker-gui/
├── main.go           # Code source principal
├── go.mod            # Dépendances Go
├── Makefile          # Commandes de build
├── .env.example      # Template de configuration
├── .gitignore        # Fichiers ignorés
└── README.md         # Cette documentation
```

## Dépendances Go

- **github.com/charmbracelet/bubbletea** - Framework TUI moderne
- **github.com/charmbracelet/lipgloss** - Styles et couleurs
- **github.com/charmbracelet/bubbles** - Composants UI réutilisables
- **github.com/joho/godotenv** - Chargement des .env

## Comparaison avec le script bash

| Aspect | Script Bash | TUI Go |
|--------|-------------|--------|
| Performance | Lent (curl, parsing) | Ultra rapide |
| Interface | Ligne de commande | TUI moderne et interactive |
| Sélection | Tout ou rien | Sélection individuelle |
| Affichage temps réel | Non | Oui |
| Navigation | Non | Oui (↑↓) |
| Portabilité | dépend de curl, jq | Binaire autonome |
| Expérience | Basique | Fluide et agréable |
| Taille | ~6KB script | ~8-10MB binaire (compressé ~3MB) |

## Commandes Makefile

```bash
make build      # Compile l'application
make run        # Compile et lance
make install    # Installation globale (sudo)
make deps       # Installe les dépendances
make clean      # Nettoie les fichiers compilés
make build-all  # Compile pour toutes les plateformes
make help       # Affiche l'aide
```

## Résolution des problèmes

### Go non installé

```bash
# Ubuntu/Debian
sudo apt install golang-go

# macOS
brew install go

# Arch Linux
sudo pacman -S go
```

### Erreur "GITLAB_TOKEN non défini"

Vérifiez:
- Le fichier `.env` existe et contient le token
- Le token est valide
- Les permissions du token incluent `read_api` et `read_repository`

### Erreur de compilation

```bash
# Nettoyer et réinstaller les dépendances
make clean
make deps
make build
```

### Conflit lors du cherry-pick

L'application s'arrête pour vous laisser résoudre:

```bash
# Voir le statut
git status

# Résoudre les conflits, puis
git add .
git cherry-pick --continue

# Ou abandonner
git cherry-pick --abort
```

## Développement

### Lancer en mode développement

```bash
# Avec rechargement automatique (nécessite air)
go install github.com/cosmtrek/air@latest
air
```

### Tests

```bash
# Exécuter les tests (si ajoutés)
go test ./...

# Avec couverture
go test -cover ./...
```

### Contribuer

1. Fork le projet
2. Créer une branche (`git checkout -b feature/nouvelle-fonctionnalite`)
3. Commit vos changements
4. Push vers la branche
5. Ouvrir une Pull Request

## Technologies

- **Go** - Langage performant et concurrent
- **Bubbletea** - Framework TUI moderne (architecture Elm)
- **Lipgloss** - Styles inline élégants
- **Bubbles** - Composants UI (input, viewport, spinner)
- **GitLab API** - Récupération des commits

## Ressources

- [Bubbletea](https://github.com/charmbracelet/bubbletea) - Framework TUI
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Styles
- [GitLab API](https://docs.gitlab.com/ee/api/) - Documentation API

## Licence

Basé sur le script bash original `get_ticket_commits.sh`.

---

Fait avec ❤️ en Go + Bubbletea
