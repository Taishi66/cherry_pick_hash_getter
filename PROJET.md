# 📁 Configuration du Projet

L'application accepte **2 formats** pour identifier le projet GitLab :

## ✅ Option 1 : Chemin du projet (RECOMMANDÉ)

Le plus simple et intuitif !

### Comment trouver le chemin ?

1. Va sur ton projet GitLab
2. Regarde l'URL dans ton navigateur
3. Le chemin est après le nom de domaine

**Exemple** :
```
URL: https://git-twister.davidson-idf.fr/davidson/eos-2022/front
Chemin: davidson/eos-2022/front
```

### Dans l'app

```
Projet (ID ou chemin): davidson/eos-2022/front
```

C'est **simple à retenir** et **lisible** ! 👍

## ✅ Option 2 : ID numérique du projet

### Comment trouver l'ID ?

1. Va sur ton projet GitLab
2. Menu latéral → **Settings** → **General**
3. En haut : "Project ID: 371"

### Dans l'app

```
Projet (ID ou chemin): 371
```

## 🔄 Exemples concrets

### Avec chemin (format lisible)
```bash
# .env
GITLAB_URL=https://git-twister.davidson-idf.fr
GITLAB_TOKEN=glpat-xxxxxxxxxxxx
PROJECT_ID=davidson/eos-2022/front
```

### Avec ID (format numérique)
```bash
# .env
GITLAB_URL=https://git-twister.davidson-idf.fr
GITLAB_TOKEN=glpat-xxxxxxxxxxxx
PROJECT_ID=371
```

**Les deux fonctionnent exactement de la même manière !** ✨

## 💡 Cas d'usage

### Chemin du projet - Quand l'utiliser ?
- ✅ Tu connais le nom du repo
- ✅ Tu veux un config lisible
- ✅ Tu partages le `.env` avec d'autres
- ✅ Tu travailles sur plusieurs projets

### ID numérique - Quand l'utiliser ?
- ✅ Tu connais déjà l'ID
- ✅ Le projet a été renommé (l'ID ne change jamais)
- ✅ Migration de projet (l'ID reste le même)

## 🔧 Projets avec caractères spéciaux

Si ton projet a des espaces ou caractères spéciaux dans le chemin :

```
groupe/mon projet/app         → groupe/mon%20projet/app
groupe/app (dev)              → groupe/app%20%28dev%29
```

**Mais l'app gère ça automatiquement !** Tu peux juste écrire le chemin normal, elle l'encodera pour toi. 🎉

## 📊 Comparaison

| Critère | Chemin | ID |
|---------|--------|-----|
| **Lisibilité** | ⭐⭐⭐⭐⭐ | ⭐⭐ |
| **Facilité** | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ |
| **Stable** | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| **Partageable** | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ |

**Recommandation** : Utilise le **chemin** sauf si tu as une raison spécifique d'utiliser l'ID.

## 🚀 Exemples réels

### Projet Front
```
Chemin: davidson/eos-2022/front
ID:     371
```

### Projet Back
```
Chemin: davidson/eos-2022/back
ID:     372  (à vérifier)
```

### Projet API
```
Chemin: davidson/eos-2022/api
ID:     373  (à vérifier)
```

## ❓ FAQ

### Puis-je mélanger les deux formats ?
Non, choisis-en un pour ton `.env`. Mais tu peux changer quand tu veux.

### Que se passe-t-il si je me trompe ?
L'app te dira : **"projet non trouvé (ID: ...)"** lors de la validation.

### Le chemin change si je renomme le projet ?
Oui ! Dans ce cas, utilise l'ID qui ne change jamais.

### L'app valide-t-elle le projet ?
Oui ! Au moment de la configuration, elle teste la connexion et vérifie que le projet existe.

---

**Conseil** : Commence avec le chemin, c'est plus simple ! 🎯
