# 🚀 Guide d'utilisation Cherry Cherry

## Lancer l'application depuis n'importe où

Après installation, Cherry Cherry est **accessible globalement** depuis n'importe quel répertoire.

### 🎯 Méthodes de lancement

```bash
# Option 1: Alias recommandé
cherry

# Option 2: Nom complet
cherry-cherry

# Option 3: Alias alternatif (court)
cc
```

### 💡 Exemples d'utilisation

```bash
# Depuis votre répertoire home
cd ~
cherry

# Depuis un projet
cd ~/projets/mon-app
cherry

# Depuis n'importe où
cd /tmp
cherry-cherry
```

## 📍 Où est installée l'application ?

```bash
# Le binaire
/usr/local/bin/cherry-cherry

# Les alias (dans votre .bashrc ou .zshrc)
alias cherry='cherry-cherry'
alias cc='cherry-cherry'
```

## 🔄 Vérifier l'installation

```bash
# Vérifier que le binaire est accessible
which cherry-cherry
# Devrait afficher: /usr/local/bin/cherry-cherry

# Vérifier l'alias
which cherry
# Devrait afficher: alias cherry='cherry-cherry'

# Test rapide
cherry --version
```

## 🛠️ Problèmes courants

### "command not found: cherry-cherry"

**Cause:** Le PATH ne contient pas `/usr/local/bin`

**Solution:**
```bash
# Vérifier le PATH
echo $PATH | grep -o "/usr/local/bin"

# Si absent, ajouter à ~/.bashrc ou ~/.zshrc:
export PATH="/usr/local/bin:$PATH"

# Puis recharger
source ~/.bashrc  # ou ~/.zshrc
```

### "command not found: cherry" (ou cc)

**Cause:** Les alias ne sont pas configurés ou le shell n'a pas été rechargé

**Solution:**
```bash
# Vérifier si l'alias existe
grep "alias cherry" ~/.bashrc  # ou ~/.zshrc

# Si absent, ajouter:
echo "alias cherry='cherry-cherry'" >> ~/.bashrc
echo "alias cc='cherry-cherry'" >> ~/.bashrc

# Recharger
source ~/.bashrc
```

### L'alias ne fonctionne pas après installation

**Cause:** Le shell actuel n'a pas rechargé la configuration

**Solutions:**

```bash
# Option 1: Recharger la configuration
source ~/.bashrc   # pour bash
source ~/.zshrc    # pour zsh

# Option 2: Utiliser le chemin complet
/usr/local/bin/cherry-cherry

# Option 3: Rafraîchir le cache du shell
hash -r

# Option 4: Ouvrir un nouveau terminal
```

## ⚙️ Configuration

Cherry Cherry cherche le fichier `.env` dans le **répertoire courant**.

```bash
# Exemple: configurer pour projet A
cd ~/projet-a
cherry  # Utilisera ~/projet-a/.env

# Exemple: configurer pour projet B
cd ~/projet-b
cherry  # Utilisera ~/projet-b/.env
```

### Configuration globale

Si vous voulez une configuration partagée:

```bash
# Créer un .env dans votre home
cat > ~/.cherry-cherry.env <<EOF
GITLAB_URL=https://gitlab.example.com
GITLAB_TOKEN=glpat-xxxxxxxxxxxx
PROJECT_ID=371
EOF

# Créer un symlink dans vos projets
cd ~/mon-projet
ln -s ~/.cherry-cherry.env .env
```

## 🎨 Workflow quotidien

```bash
# 1. Aller dans votre projet
cd ~/mon-projet

# 2. Lancer Cherry Cherry
cherry

# 3. Ajouter un ticket (menu option 1)
#    Entrer: 8577

# 4. Voir les commits (menu option 2)
#    Naviguer avec ↑↓
#    Trier avec 'c' ou 't'

# 5. Copier le hash affiché et cherry-pick
git cherry-pick <hash>
```

## 📝 Astuces pro

### Alias personnalisés

Vous pouvez créer vos propres alias:

```bash
# Dans ~/.bashrc ou ~/.zshrc

# Alias ultra-court
alias c='cherry-cherry'

# Avec configuration spécifique
alias cc-prod='cd ~/prod && cherry-cherry'
alias cc-dev='cd ~/dev && cherry-cherry'

# Avec projet précis
alias cc-front='GITLAB_PROJECT=capgemini/project/frontend cherry-cherry'
```

### Fonction bash avancée

```bash
# Ajouter à ~/.bashrc
cherry-ticket() {
    cherry-cherry "$1"
}

# Usage
cherry-ticket 8577
```

### Intégration avec git alias

```bash
# Dans ~/.gitconfig
[alias]
    cp = !cherry-cherry

# Usage
git cp
```

## 🔍 Debugging

### Mode verbose (quand implémenté)

```bash
cherry-cherry --debug
# ou
CHERRY_DEBUG=1 cherry
```

### Vérifier la configuration

```bash
# Afficher la config actuelle
cat .env

# Tester la connexion GitLab
curl -H "PRIVATE-TOKEN: $GITLAB_TOKEN" "$GITLAB_URL/api/v4/projects/$PROJECT_ID"
```

## 📚 Ressources

- **README**: Documentation complète
- **CHANGELOG**: Historique des versions
- **Issues**: Rapporter un bug

---

**Besoin d'aide ?** Lancez `cherry-cherry --help` ou consultez le README.md
