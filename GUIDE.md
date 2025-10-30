# 🚀 Guide de démarrage rapide

## Premier lancement

### 1. Lancer l'application

```bash
./bin/cherry-picker
```

### 2. Configuration initiale

Si c'est la première fois (ou si pas de `.env`), tu verras l'écran de configuration :

```
⚙️  Configuration
Configurez vos credentials GitLab

┌─────────────────────────────────────────────┐
│ URL GitLab:                                 │
│ https://git-twister.davidson-idf.fr        │
│                                             │
│ Token d'accès:                              │
│ ••••••••••••••••••••••••••••               │
│                                             │
│ ID du projet:                               │
│ 371                                         │
└─────────────────────────────────────────────┘

╭─────────────────────────╮
│  Sauvegarder et tester  │
╰─────────────────────────╯
```

**Remplis les champs** :
- **URL GitLab** : `https://git-twister.davidson-idf.fr`
- **Token** : `glpat-fkfIgeWTHOWE22s8UTLq_W86MQp1OjZiCA.01.0y1r2k52f` (ton token existant)
- **ID du projet** : `371`

**Navigation** :
- `Tab` : Passer au champ suivant
- `Shift+Tab` : Champ précédent
- `Entrée` : Valider et tester

### 3. Validation automatique

L'app va :
1. Tester la connexion à l'API GitLab
2. Vérifier que le token est valide
3. Vérifier que le projet existe
4. **Sauvegarder automatiquement** dans `.env`

Si tout est OK ✓, tu passes au menu principal !

## Menu principal

```
🍒 Menu Principal
Tickets ajoutés: 0

→ 1. Ajouter un ticket
  2. Voir les tickets
  3. Tester la configuration
  4. Quitter
```

### Option 1 : Ajouter un ticket

1. Sélectionne "1. Ajouter un ticket"
2. Entre le numéro : `1234` ou `PROJ-1234`
3. Appuie sur `Entrée`

L'app recherche automatiquement les commits pour ce ticket.

### Option 2 : Voir les tickets

Liste tous les tickets ajoutés dans la session (à venir).

### Option 3 : Tester la configuration

Valide que la connexion GitLab fonctionne toujours.

## Workflow complet

```
Lancement
   ↓
[Si pas de config]
   ↓
Configuration → Validation → Sauvegarde .env
   ↓
Menu Principal
   ↓
Ajouter un ticket
   ↓
Recherche des commits
   ↓
Liste des commits (sélection)
   ↓
Cherry-pick
   ↓
Résultats
   ↓
Retour au menu (ajouter un autre ticket)
```

## Écran de sélection des commits

```
Commits pour le ticket: 1234
Trouvé 3 commit(s)

→ [✓] abc1234 - Fix bug login
    Auteur: Jean Dupont

  [✓] def5678 - Add validation
    Auteur: Marie Martin

  [ ] ghi9012 - Refactor code
    Auteur: Paul Durand
```

**Navigation** :
- `↑` / `↓` (ou `K` / `J`) : Naviguer entre les commits
- `Espace` : Sélectionner/désélectionner le commit actuel
- `A` : Tout sélectionner/désélectionner
- `Entrée` : Lancer le cherry-pick
- `Esc` : Retour au menu

## Cherry-pick en cours

```
Cherry-pick en cours...
Succès: 2 | Échecs: 0

┌────────────────────────────────────┐
│ ✓ abc1234 - Fix bug login         │
│ ✓ def5678 - Add validation         │
└────────────────────────────────────┘

Patientez...
```

## Résultats

```
✓ Cherry-pick terminé avec succès!

Succès: 2
Échecs: 0

┌────────────────────────────────────┐
│ ✓ abc1234 - Fix bug login         │
│ ✓ def5678 - Add validation         │
└────────────────────────────────────┘

╭──────────╮  ╭──────────╮
│ M: Menu  │  │ Q: Quitter│
╰──────────╯  ╰──────────╯
```

Appuie sur `M` pour retourner au menu et ajouter un autre ticket !

## Raccourcis clavier globaux

| Touche | Action |
|--------|--------|
| `Ctrl+C` | Quitter (partout) |
| `Q` | Quitter |
| `Entrée` | Valider / Continuer |
| `Esc` | Retour (si applicable) |
| `↑` `↓` | Naviguer |
| `Tab` | Champ suivant (config) |

## Avantages du nouveau workflow

✅ **Configuration guidée** - Plus besoin de créer manuellement le .env
✅ **Validation automatique** - Teste la connexion avant de continuer
✅ **Multi-tickets** - Ajoute plusieurs tickets dans une session
✅ **Token masqué** - Sécurité du token (mode password)
✅ **Retour au menu** - Enchaîne les cherry-picks facilement
✅ **Test de config** - Vérifie que tout fonctionne sans chercher de commits

## Fichiers créés

### `.env` (sauvegardé automatiquement)

```bash
# Configuration GitLab Cherry Picker
# Généré automatiquement le 2025-10-30 08:45:12

GITLAB_URL=https://git-twister.davidson-idf.fr
GITLAB_TOKEN=glpat-fkfIgeWTHOWE22s8UTLq_W86MQp1OjZiCA.01.0y1r2k52f
PROJECT_ID=371
```

Permissions : `0600` (lecture/écriture propriétaire uniquement)

## Résolution des problèmes

### "token invalide"
- Vérifie que le token est correct
- Vérifie qu'il n'a pas expiré
- Crée un nouveau token sur GitLab

### "projet non trouvé"
- Vérifie l'ID du projet
- Va sur GitLab → Projet → Settings → General (l'ID est affiché)

### "erreur de connexion"
- Vérifie l'URL GitLab
- Vérifie ta connexion internet
- Vérifie que le serveur GitLab est accessible

### Recommencer la configuration

```bash
# Supprime le .env
rm .env

# Relance l'app
./bin/cherry-picker
```

L'écran de configuration s'affichera automatiquement.

## Exemple de session complète

```bash
# 1. Lance l'app
./bin/cherry-picker

# 2. Si config existe déjà
# → Écran d'accueil → Entrée

# 3. Menu principal
# → "1" ou flèches + Entrée

# 4. Ticket 1
# → Tape "1234" + Entrée
# → Sélectionne les commits
# → Entrée pour cherry-pick
# → M pour retour menu

# 5. Ticket 2
# → "1" pour nouveau ticket
# → Tape "5678" + Entrée
# → Cherry-pick
# → M pour retour menu

# 6. Quitter
# → "4" ou Q
```

## Conseil pro 💡

Garde l'app ouverte pendant toute ta session de travail ! Tu peux enchaîner plusieurs tickets sans relancer l'application.

---

Profite de ta nouvelle TUI super fluide ! 🍒✨
