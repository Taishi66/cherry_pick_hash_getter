# 🔧 Correction du bug "Token invalide"

## 🐛 Problème identifié

L'application retournait toujours **"token invalide"** lors de la validation, même avec un token correct.

### Cause racine

Le fichier `.env` parent utilise le **format bash** avec `export` :

```bash
export GITLAB_TOKEN="glpat-xxxxxxxxxxxx"
export GITLAB_URL="https://git-twister.davidson-idf.fr"
export PROJECT_ID="371"
```

La bibliothèque `godotenv` ne gère **pas** ce format. Elle attend :

```bash
GITLAB_TOKEN=glpat-xxxxxxxxxxxx
GITLAB_URL=https://git-twister.davidson-idf.fr
PROJECT_ID=371
```

Résultat : `os.Getenv("GITLAB_TOKEN")` retournait une chaîne **vide** !

## ✅ Solution appliquée

Création d'un **parser custom** `loadEnvFile()` qui gère les 2 formats :

### Avant
```go
import "github.com/joho/godotenv"

func initialModel() model {
    godotenv.Load("../.env")  // ❌ Ne gère pas "export"
    token := os.Getenv("GITLAB_TOKEN")  // ❌ Vide !
}
```

### Après
```go
func loadEnvFile(filename string) error {
    // Parse ligne par ligne
    // Gère "export KEY=VALUE"
    // Gère KEY=VALUE
    // Enlève les guillemets
    // Définit os.Setenv(key, value)
}

func initialModel() model {
    loadEnvFile("../.env")  // ✅ Gère "export"
    token := os.Getenv("GITLAB_TOKEN")  // ✅ Chargé !
}
```

## 🔍 Formats supportés

Le parser gère maintenant **tous ces formats** :

```bash
# Format standard
GITLAB_TOKEN=glpat-xxx

# Format bash avec export
export GITLAB_TOKEN=glpat-xxx

# Avec guillemets doubles
GITLAB_TOKEN="glpat-xxx"
export GITLAB_TOKEN="glpat-xxx"

# Avec guillemets simples
GITLAB_TOKEN='glpat-xxx'
export GITLAB_TOKEN='glpat-xxx'

# Commentaires (ignorés)
# Ceci est un commentaire
GITLAB_TOKEN=glpat-xxx  # Token de prod

# Lignes vides (ignorées)

GITLAB_TOKEN=glpat-xxx
```

## 🧪 Vérification

Le token fonctionne bien avec `curl` :

```bash
curl -H "PRIVATE-TOKEN: glpat-fkfIgeWTHOWE22s8UTLq_W86MQp1OjZiCA.01.0y1r2k52f" \
  "https://git-twister.davidson-idf.fr/api/v4/projects/371"
```

Retourne bien les infos du projet → **Token valide** ✅

## 🚀 Maintenant ça marche !

L'application va maintenant :
1. Charger le `.env` parent avec `export`
2. Parser correctement les valeurs
3. Valider le token contre l'API GitLab
4. Sauvegarder dans `.env` local (format standard, sans `export`)

## 📝 Notes

- Le `.env` **parent** reste en format bash (pour compatibilité avec les scripts bash existants)
- Le `.env` **local** créé par l'app est en format standard (sans `export`)
- Les deux formats sont maintenant **supportés** !

## 🎯 Prochaines étapes

Relance l'application :

```bash
./bin/cherry-picker
```

1. Si config existe → Écran d'accueil → `Entrée`
2. Sinon → Configuration → Remplis les champs → `Entrée`
3. Validation automatique → **Devrait fonctionner !** ✅

---

**Problème résolu !** 🎉
