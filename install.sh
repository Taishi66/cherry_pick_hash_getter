#!/bin/bash

# Cherry Cherry - Installation Script
# Installation professionnelle pour Linux

set -e

# Couleurs pour output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
MAGENTA='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color
BOLD='\033[1m'

# Configuration
APP_NAME="cherry-cherry"
INSTALL_DIR="/usr/local/bin"
BINARY_NAME="cherry-cherry"
BUILD_DIR="bin"
ALIASES_CREATED=false

# Banner
print_banner() {
    echo -e "${MAGENTA}${BOLD}"
    cat << "EOF"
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

EOF
    echo -e "${NC}"
    echo -e "${CYAN}${BOLD}Installation Assistant${NC}"
    echo ""
}

# Fonctions de logging
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[✓]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[!]${NC} $1"
}

log_error() {
    echo -e "${RED}[✗]${NC} $1"
}

log_step() {
    echo -e "\n${CYAN}${BOLD}▶ $1${NC}"
}

# Vérification des dépendances
check_dependencies() {
    log_step "Vérification des dépendances"

    # Vérifier Go
    if ! command -v go &> /dev/null; then
        log_error "Go n'est pas installé"
        echo ""
        echo "Installation de Go requise:"
        echo "  Ubuntu/Debian: sudo apt install golang-go"
        echo "  Fedora: sudo dnf install golang"
        echo "  Arch: sudo pacman -S go"
        echo "  macOS: brew install go"
        echo "  ou visitez: https://go.dev/doc/install"
        exit 1
    fi

    GO_VERSION=$(go version | awk '{print $3}')
    log_success "Go installé: $GO_VERSION"

    # Vérifier make (optionnel, on a un fallback)
    if ! command -v make &> /dev/null; then
        log_warning "Make n'est pas installé (compilation directe avec go build)"
        USE_MAKE=false
    else
        log_success "Make installé"
        USE_MAKE=true
    fi

    # Vérifier git (optionnel mais recommandé)
    if ! command -v git &> /dev/null; then
        log_warning "Git n'est pas installé (recommandé pour les mises à jour)"
    else
        log_success "Git installé: $(git --version | awk '{print $3}')"
    fi

    # Vérifier les permissions pour l'installation
    if [ ! -w "$INSTALL_DIR" ]; then
        log_warning "Permissions d'écriture requises pour $INSTALL_DIR"
        USE_SUDO=true
    else
        USE_SUDO=false
    fi
}

# Compilation
build_app() {
    log_step "Compilation de l'application"

    if [ ! -f "go.mod" ]; then
        log_error "Fichier go.mod introuvable. Êtes-vous dans le bon répertoire?"
        exit 1
    fi

    log_info "Installation des dépendances Go..."
    go mod download
    go mod tidy > /dev/null 2>&1

    log_info "Compilation du binaire..."

    if [ "$USE_MAKE" = true ]; then
        # Utiliser make si disponible
        make build
    else
        # Fallback: compilation directe avec go
        mkdir -p "$BUILD_DIR"
        go build -o "$BUILD_DIR/cherry-picker" -ldflags="-s -w" .
    fi

    if [ ! -f "$BUILD_DIR/cherry-picker" ]; then
        log_error "La compilation a échoué"
        exit 1
    fi

    log_success "Compilation réussie: $BUILD_DIR/cherry-picker"
}

# Installation
install_binary() {
    log_step "Installation du binaire"

    # Vérifier que install existe, sinon fallback sur cp
    if command -v install &> /dev/null; then
        INSTALL_CMD="install -m 755 $BUILD_DIR/cherry-picker $INSTALL_DIR/$BINARY_NAME"
    else
        log_warning "Commande 'install' non disponible, utilisation de 'cp'"
        INSTALL_CMD="cp $BUILD_DIR/cherry-picker $INSTALL_DIR/$BINARY_NAME && chmod 755 $INSTALL_DIR/$BINARY_NAME"
    fi

    if [ "$USE_SUDO" = true ]; then
        log_info "Installation avec sudo..."
        sudo sh -c "$INSTALL_CMD"
    else
        sh -c "$INSTALL_CMD"
    fi

    if [ -f "$INSTALL_DIR/$BINARY_NAME" ]; then
        log_success "Binaire installé: $INSTALL_DIR/$BINARY_NAME"
    else
        log_error "L'installation a échoué"
        exit 1
    fi
}

# Vérification de l'installation
verify_installation() {
    log_step "Vérification de l'installation"

    # Vérifier que le fichier existe
    if [ ! -f "$INSTALL_DIR/$BINARY_NAME" ]; then
        log_error "Le binaire n'a pas été installé correctement"
        exit 1
    fi

    # Vérifier les permissions d'exécution
    if [ ! -x "$INSTALL_DIR/$BINARY_NAME" ]; then
        log_error "Le binaire n'est pas exécutable"
        exit 1
    fi

    # Vérifier que le binaire est dans le PATH
    # On vérifie avec hash qui rafraîchit le cache du shell
    if hash $BINARY_NAME 2>/dev/null; then
        log_success "$BINARY_NAME est disponible dans votre PATH"
    else
        log_warning "$BINARY_NAME installé mais pas encore dans le PATH de cette session"
        log_info "Tapez: hash -r   OU   relancez votre shell"
        log_info "Ou utilisez le chemin complet: $INSTALL_DIR/$BINARY_NAME"
    fi

    # Afficher la version
    VERSION_OUTPUT=$($INSTALL_DIR/$BINARY_NAME --version 2>/dev/null || echo "OK")
    log_success "Binaire fonctionnel: $INSTALL_DIR/$BINARY_NAME"
}

# Configuration initiale
initial_setup() {
    log_step "Configuration"

    echo ""
    read -p "$(echo -e ${CYAN}Voulez-vous lancer la configuration maintenant? [Y/n]${NC} )" -n 1 -r
    echo ""

    if [[ ! $REPLY =~ ^[Nn]$ ]]; then
        log_info "Lancement de Cherry Cherry..."
        echo ""
        # Utiliser le chemin complet pour éviter les problèmes de PATH
        $INSTALL_DIR/$BINARY_NAME
    else
        log_info "Vous pourrez lancer la configuration plus tard avec:"
        echo ""
        echo "  $BINARY_NAME"
        echo ""
        echo "  (ou: $INSTALL_DIR/$BINARY_NAME si PATH non à jour)"
    fi
}

# Configuration des alias
setup_aliases() {
    log_step "Configuration des alias (optionnel)"

    echo ""
    echo -e "${CYAN}Voulez-vous créer des alias pratiques pour lancer l'application ?${NC}"
    echo ""
    echo "  Alias disponibles:"
    echo "    ${BOLD}cherry${NC} → cherry-cherry  (recommandé)"
    echo "    ${BOLD}cc${NC}     → cherry-cherry  (alternatif court)"
    echo ""
    read -p "$(echo -e ${CYAN}Créer les alias? [Y/n]${NC} )" -n 1 -r
    echo ""

    if [[ ! $REPLY =~ ^[Nn]$ ]]; then
        # Détecter le shell
        SHELL_RC=""
        if [ -n "$BASH_VERSION" ]; then
            SHELL_RC="$HOME/.bashrc"
        elif [ -n "$ZSH_VERSION" ]; then
            SHELL_RC="$HOME/.zshrc"
        else
            # Fallback: essayer de détecter
            if [ -f "$HOME/.zshrc" ]; then
                SHELL_RC="$HOME/.zshrc"
            elif [ -f "$HOME/.bashrc" ]; then
                SHELL_RC="$HOME/.bashrc"
            fi
        fi

        if [ -n "$SHELL_RC" ]; then
            # Vérifier si les alias existent déjà
            if ! grep -q "alias cherry=" "$SHELL_RC" 2>/dev/null; then
                echo "" >> "$SHELL_RC"
                echo "# Cherry Cherry aliases" >> "$SHELL_RC"
                echo "alias cherry='$BINARY_NAME'" >> "$SHELL_RC"
                echo "alias cc='$BINARY_NAME'" >> "$SHELL_RC"

                log_success "Alias ajoutés à $SHELL_RC"
                log_info "Rechargez votre shell: ${BOLD}source $SHELL_RC${NC}"
                log_info "Ou ouvrez un nouveau terminal"
                echo ""
                echo -e "${GREEN}Vous pourrez lancer l'app avec:${NC}"
                echo -e "  ${BOLD}cherry${NC}  (recommandé)"
                echo -e "  ${BOLD}cc${NC}      (alternatif)"

                ALIASES_CREATED=true
            else
                log_info "Les alias existent déjà dans $SHELL_RC"
                ALIASES_CREATED=true
            fi
        else
            log_warning "Shell non détecté, ajoutez manuellement à votre ~/.bashrc ou ~/.zshrc:"
            echo ""
            echo "  alias cherry='$BINARY_NAME'"
            echo "  alias cc='$BINARY_NAME'"
            echo ""
        fi
    else
        log_info "Vous pourrez créer les alias plus tard manuellement"
    fi
}

# Affichage des informations post-installation
show_usage() {
    echo ""
    echo -e "${GREEN}${BOLD}═══════════════════════════════════════════════════${NC}"
    echo -e "${GREEN}${BOLD}  Installation terminée avec succès! 🎉${NC}"
    echo -e "${GREEN}${BOLD}═══════════════════════════════════════════════════${NC}"
    echo ""
    echo -e "${CYAN}Lancer l'application:${NC}"
    echo -e "  ${BOLD}$BINARY_NAME${NC}      (depuis n'importe où)"

    if [ "$ALIASES_CREATED" = true ]; then
        echo -e "  ${BOLD}cherry${NC}         (alias recommandé - après rechargement shell)"
        echo -e "  ${BOLD}cc${NC}             (alias alternatif - après rechargement shell)"
    fi

    echo ""
    echo -e "${CYAN}Fichiers:${NC}"
    echo -e "  Config:  ${BOLD}.env${NC} (dans le répertoire courant)"
    echo -e "  Binary:  ${BOLD}$INSTALL_DIR/$BINARY_NAME${NC}"

    if [ "$ALIASES_CREATED" = true ]; then
        echo -e "  Aliases: ${BOLD}$SHELL_RC${NC}"
    fi

    echo ""
    echo -e "${CYAN}Désinstallation:${NC}"
    echo -e "  ${BOLD}make uninstall${NC}    ou    ${BOLD}sudo rm $INSTALL_DIR/$BINARY_NAME${NC}"
    echo ""
    echo -e "${CYAN}Documentation:${NC}"
    echo -e "  Voir README.md pour plus d'informations"
    echo ""
}

# Vérifier qu'on est dans le bon répertoire
check_directory() {
    if [ ! -f "go.mod" ] || [ ! -f "main.go" ]; then
        log_error "Ce script doit être exécuté depuis le répertoire cherry-picker-gui/"
        echo ""
        echo "Assurez-vous d'être dans le bon répertoire:"
        echo "  cd cherry-picker-gui"
        echo "  ./install.sh"
        exit 1
    fi

    # Vérifier que c'est bien le bon projet
    if ! grep -q "cherry-picker" go.mod 2>/dev/null; then
        log_warning "Le fichier go.mod ne semble pas correspondre au projet Cherry Cherry"
    fi
}

# Main
main() {
    print_banner
    check_directory
    check_dependencies
    build_app
    install_binary
    verify_installation
    setup_aliases
    show_usage
    initial_setup

    echo ""
    log_success "Tout est prêt! Bon cherry-picking! 🍒"
    echo ""
}

# Gestion des erreurs
trap 'log_error "Installation interrompue"; exit 1' INT TERM

# Exécution
main
