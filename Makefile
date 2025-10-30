.PHONY: build run install uninstall clean deps test dev setup help default

# Variables
BINARY_NAME=cherry-picker
INSTALL_NAME=cherry-cherry
BUILD_DIR=bin
INSTALL_DIR=/usr/local/bin
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags="-s -w -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Default target
default: help

# Build the application
build: deps
	@echo "📦 Installation des dépendances..."
	@echo "🔨 Compilation de l'application..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(LDFLAGS) .
	@echo "✅ Binaire créé: $(BUILD_DIR)/$(BINARY_NAME)"

# Install dependencies
deps:
	@go mod download
	@go mod tidy > /dev/null 2>&1

# Run the application
run: build
	@echo "🚀 Lancement de l'application..."
	@./$(BUILD_DIR)/$(BINARY_NAME)

# Development mode (rebuild on change)
dev:
	@echo "🔧 Mode développement (Ctrl+C pour quitter)"
	@which watchexec > /dev/null 2>&1 || (echo "❌ watchexec non installé. Installez avec: cargo install watchexec-cli" && exit 1)
	@watchexec -r -c -e go "make run"

# Run tests
test:
	@echo "🧪 Exécution des tests..."
	@go test -v ./... -cover
	@echo "✅ Tests terminés"

# Install globally (with smart sudo detection)
install: build
	@echo "📥 Installation globale..."
	@if [ -w $(INSTALL_DIR) ]; then \
		install -m 755 $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_DIR)/$(INSTALL_NAME); \
	else \
		echo "🔐 Permissions sudo requises pour $(INSTALL_DIR)"; \
		sudo install -m 755 $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_DIR)/$(INSTALL_NAME); \
	fi
	@echo "✅ Installé: $(INSTALL_DIR)/$(INSTALL_NAME)"
	@echo "💡 Lancer avec: $(INSTALL_NAME)"

# Uninstall
uninstall:
	@echo "🗑️  Désinstallation..."
	@if [ -f $(INSTALL_DIR)/$(INSTALL_NAME) ]; then \
		if [ -w $(INSTALL_DIR) ]; then \
			rm -f $(INSTALL_DIR)/$(INSTALL_NAME); \
		else \
			sudo rm -f $(INSTALL_DIR)/$(INSTALL_NAME); \
		fi; \
		echo "✅ $(INSTALL_NAME) désinstallé"; \
	else \
		echo "⚠️  $(INSTALL_NAME) n'est pas installé"; \
	fi

# Clean build artifacts
clean:
	@echo "🧹 Nettoyage..."
	@rm -rf $(BUILD_DIR)
	@go clean
	@echo "✅ Nettoyage terminé"

# Setup development environment
setup:
	@echo "🔧 Configuration de l'environnement de développement..."
	@go install github.com/cosmtrek/air@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "✅ Environnement configuré"

# Build for multiple platforms
build-all: deps
	@echo "🔨 Compilation multi-plateforme..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(LDFLAGS) .
	@GOOS=linux GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 $(LDFLAGS) .
	@GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(LDFLAGS) .
	@GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(LDFLAGS) .
	@GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(LDFLAGS) .
	@echo "✅ Binaires créés dans $(BUILD_DIR)/"

# Lint code
lint:
	@echo "🔍 Analyse du code..."
	@which golangci-lint > /dev/null 2>&1 || (echo "❌ golangci-lint non installé. Lancer: make setup" && exit 1)
	@golangci-lint run ./...
	@echo "✅ Analyse terminée"

# Format code
fmt:
	@echo "🎨 Formatage du code..."
	@go fmt ./...
	@echo "✅ Code formaté"

# Show help
help:
	@echo ""
	@echo "  ██████╗██╗  ██╗███████╗██████╗ ██████╗ ██╗   ██╗"
	@echo " ██╔════╝██║  ██║██╔════╝██╔══██╗██╔══██╗╚██╗ ██╔╝"
	@echo " ██║     ███████║█████╗  ██████╔╝██████╔╝ ╚████╔╝ "
	@echo " ██║     ██╔══██║██╔══╝  ██╔══██╗██╔══██╗  ╚██╔╝  "
	@echo " ╚██████╗██║  ██║███████╗██║  ██║██║  ██║   ██║   "
	@echo "  ╚═════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚═╝  ╚═╝   ╚═╝   "
	@echo ""
	@echo " ██████╗██╗  ██╗███████╗██████╗ ██████╗ ██╗   ██╗"
	@echo "██╔════╝██║  ██║██╔════╝██╔══██╗██╔══██╗╚██╗ ██╔╝"
	@echo "██║     ███████║█████╗  ██████╔╝██████╔╝ ╚████╔╝ "
	@echo "██║     ██╔══██║██╔══╝  ██╔══██╗██╔══██╗  ╚██╔╝  "
	@echo "╚██████╗██║  ██║███████╗██║  ██║██║  ██║   ██║   "
	@echo " ╚═════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚═╝  ╚═╝   ╚═╝   "
	@echo ""
	@echo "Cherry Cherry - GitLab Cherry-Pick Assistant"
	@echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
	@echo ""
	@echo "📦 COMMANDES PRINCIPALES:"
	@echo "  make build         Compiler l'application"
	@echo "  make run           Compiler et lancer"
	@echo "  make install       Installer globalement (/usr/local/bin)"
	@echo "  make uninstall     Désinstaller"
	@echo "  make clean         Nettoyer les fichiers compilés"
	@echo ""
	@echo "🛠️  DÉVELOPPEMENT:"
	@echo "  make dev           Mode développement (auto-reload)"
	@echo "  make test          Exécuter les tests"
	@echo "  make lint          Analyser le code"
	@echo "  make fmt           Formater le code"
	@echo "  make setup         Configurer l'environnement de dev"
	@echo ""
	@echo "🌍 DISTRIBUTION:"
	@echo "  make build-all     Compiler pour toutes les plateformes"
	@echo ""
	@echo "💡 QUICK START:"
	@echo "  ./install.sh       Installation automatique complète"
	@echo ""
	@echo "📖 Plus d'infos: README.md"
	@echo ""
