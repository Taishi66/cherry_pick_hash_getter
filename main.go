package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Couleurs ADAPTATIVES pour haute visibilité (fond clair ET fond foncé)
var (
	// Couleurs primaires avec bon contraste sur les deux fonds
	colorPrimary = lipgloss.AdaptiveColor{Light: "#0050C0", Dark: "#61AFEF"} // Bleu foncé/Bleu clair
	colorSuccess = lipgloss.AdaptiveColor{Light: "#008000", Dark: "#98C379"} // Vert foncé/Vert clair
	colorWarning = lipgloss.AdaptiveColor{Light: "#B8860B", Dark: "#E5C07B"} // Jaune foncé/Jaune clair
	colorError   = lipgloss.AdaptiveColor{Light: "#C00000", Dark: "#E06C75"} // Rouge foncé/Rouge clair
	colorMuted   = lipgloss.AdaptiveColor{Light: "#4A4A4A", Dark: "#AAAAAA"} // Gris foncé/Gris très clair - MEILLEURE LISIBILITÉ
	colorHighlight = lipgloss.AdaptiveColor{Light: "#8B008B", Dark: "#C678DD"} // Violet foncé/Violet clair
	colorBorder  = lipgloss.AdaptiveColor{Light: "#AAAAAA", Dark: "#555555"} // Gris moyen pour bordures

	// Couleur de texte normale (haute lisibilité)
	colorText = lipgloss.AdaptiveColor{Light: "#1A1A1A", Dark: "#E0E0E0"} // Presque noir/Presque blanc

	// Couleur de fond pour éléments actifs (haute visibilité)
	colorActiveBg = lipgloss.AdaptiveColor{Light: "#E0E0E0", Dark: "#2A2A2A"} // Gris clair/Gris foncé
)

// Styles avec HAUTE VISIBILITÉ (gras, contraste, bordures marquées)
var (
	// Titres très visibles
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Underline(true).
		Foreground(colorPrimary).
		MarginBottom(1)

	subtitleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(colorMuted)

	// Champs de formulaire avec bordure double
	focusedStyle = lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(colorSuccess).
		Padding(1, 2)

	// Messages d'erreur très visibles
	errorStyle = lipgloss.NewStyle().
		Foreground(colorError).
		Bold(true).
		Underline(true)

	// Messages de succès marqués
	successStyle = lipgloss.NewStyle().
		Foreground(colorSuccess).
		Bold(true)

	// Avertissements marqués
	warningStyle = lipgloss.NewStyle().
		Foreground(colorWarning).
		Bold(true)

	// Info visible
	infoStyle = lipgloss.NewStyle().
		Foreground(colorPrimary).
		Bold(true)

	// Boutons avec bordure
	buttonStyle = lipgloss.NewStyle().
		Foreground(colorMuted).
		Border(lipgloss.NormalBorder()).
		BorderForeground(colorBorder).
		Padding(0, 1).
		MarginRight(1)

	// Bouton actif très visible (inversé avec fond)
	activeButtonStyle = lipgloss.NewStyle().
		Foreground(colorSuccess).
		Background(colorActiveBg).
		Border(lipgloss.ThickBorder()).
		BorderForeground(colorSuccess).
		Padding(0, 1).
		MarginRight(1).
		Bold(true)

	// Menu items avec fond pour sélection
	menuItemStyle = lipgloss.NewStyle().
		Padding(0, 2)

	selectedMenuItemStyle = lipgloss.NewStyle().
		Padding(0, 2).
		Foreground(colorSuccess).
		Background(colorActiveBg).
		Bold(true)

	// Panneau principal avec bordure double
	panelStyle = lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(colorBorder).
		Padding(1, 2)

	// Panneau de détails avec bordure épaisse
	detailsPanelStyle = lipgloss.NewStyle().
		Border(lipgloss.ThickBorder()).
		BorderForeground(colorPrimary).
		Padding(1, 1)

	// Barre de status marquée
	statusBarStyle = lipgloss.NewStyle().
		Foreground(colorMuted).
		Background(colorActiveBg).
		Padding(0, 1).
		Bold(true)

	// Hash très visible (jaune/orange)
	hashStyle = lipgloss.NewStyle().
		Foreground(colorWarning).
		Bold(true)
)

// Types
type state int

const (
	stateSetup state = iota
	stateValidating
	stateValidationSuccess
	stateMenu
	stateTicketInput
	stateLoading
	stateCommitView
)

type Commit struct {
	ShortID   string    `json:"short_id"`
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author_name"`
	CreatedAt time.Time `json:"created_at"`
	Ticket    string    // Numéro du ticket associé
}

type TicketData struct {
	Number  string
	Commits []Commit
}

type sortMode int

const (
	sortChronological sortMode = iota
	sortByTicket
)

type validationMsg struct {
	success bool
	err     error
}

type searchMsg struct {
	ticket  string
	commits []Commit
	err     error
}

type autoTransitionMsg struct{}

func doAutoTransition() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
		return autoTransitionMsg{}
	})
}

// Model
type model struct {
	state           state
	setupInputs     []textinput.Model
	setupFocusIndex int
	ticketInput     textinput.Model
	gitlabURL       string
	gitlabToken     string
	projectID       string
	tickets          []TicketData
	searchedTickets  []string // Tous les tickets recherchés (avec ou sans commits)
	emptyTickets     []string // Tickets sans commits
	currentTicket    string
	allCommits       []Commit // Tous les commits de tous les tickets
	pendingSearches  int      // Nombre de recherches en cours
	totalSearches    int      // Total de recherches lancées
	spinner              spinner.Model
	loading              string
	err                  error
	menuCursor           int
	currentSortMode      sortMode
	commitsTable         table.Model
	selectedCommitIndex  int
	detailsPanelWidth    int
	width                int
	height               int
	configExists         bool
	configValid          bool
}

func initialModel() model {
	// Charge les variables d'environnement avec support du format bash
	_ = loadEnvFile("../.env")
	_ = loadEnvFile(".env")

	gitlabURL := os.Getenv("GITLAB_URL")
	gitlabToken := os.Getenv("GITLAB_TOKEN")
	projectID := os.Getenv("PROJECT_ID")

	configExists := gitlabToken != "" && gitlabURL != "" && projectID != ""

	// Input pour le ticket
	ti := textinput.New()
	ti.Placeholder = "Ex: 1234 ou PROJ-1234"
	ti.CharLimit = 50
	ti.Width = 40

	// Inputs pour le setup
	setupInputs := make([]textinput.Model, 3)

	setupInputs[0] = textinput.New()
	setupInputs[0].Placeholder = "https://gitlab.com"
	setupInputs[0].CharLimit = 200
	setupInputs[0].Width = 50
	setupInputs[0].SetValue(gitlabURL)

	setupInputs[1] = textinput.New()
	setupInputs[1].Placeholder = "glpat-xxxxxxxxxxxx"
	setupInputs[1].CharLimit = 200
	setupInputs[1].Width = 50
	setupInputs[1].SetValue(gitlabToken)
	setupInputs[1].EchoMode = textinput.EchoPassword
	setupInputs[1].EchoCharacter = '•'

	setupInputs[2] = textinput.New()
	setupInputs[2].Placeholder = "371 ou capgemini/project/frontend"
	setupInputs[2].CharLimit = 200
	setupInputs[2].Width = 50
	setupInputs[2].SetValue(projectID)

	setupInputs[0].Focus()

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("#00FFFF"))

	// Démarre directement sur le menu (ou setup si pas de config)
	initialState := stateMenu
	if !configExists {
		initialState = stateSetup
	}

	return model{
		state:             initialState,
		setupInputs:       setupInputs,
		setupFocusIndex:   0,
		ticketInput:       ti,
		gitlabURL:         gitlabURL,
		gitlabToken:       gitlabToken,
		projectID:         projectID,
		spinner:           s,
		tickets:           []TicketData{},
		allCommits:        []Commit{},
		detailsPanelWidth: 40, // Sera recalculé dynamiquement
		configExists:      configExists,
		configValid:       configExists,
	}
}

// loadEnvFile charge un fichier .env en gérant le format bash (avec export)
func loadEnvFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err // Fichier n'existe pas, pas grave
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Ignore les commentaires et lignes vides
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Enlève "export " si présent
		line = strings.TrimPrefix(line, "export ")
		line = strings.TrimSpace(line)

		// Parse KEY=VALUE
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Enlève les guillemets autour de la valeur
		value = strings.Trim(value, `"`)
		value = strings.Trim(value, `'`)

		// Définit la variable d'environnement
		os.Setenv(key, value)
	}

	return scanner.Err()
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// encodeProjectID encode le project ID pour l'utiliser dans l'URL
// Accepte soit un ID numérique (371) soit un chemin (capgemini/project/frontend)
func encodeProjectID(projectID string) string {
	// Si c'est un chemin (contient /), on URL-encode TOUT y compris les /
	if strings.Contains(projectID, "/") {
		// QueryEscape encode les / en %2F (PathEscape ne le fait pas!)
		return url.QueryEscape(projectID)
	}
	// Sinon c'est déjà un ID numérique, on retourne tel quel
	return projectID
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.state {
		case stateSetup:
			switch msg.String() {
			case "ctrl+c":
				return m, tea.Quit
			case "esc":
				// Retour au menu si on vient du menu, sinon quitter
				if m.configValid {
					m.state = stateMenu
					m.menuCursor = 0
					return m, nil
				}
				return m, tea.Quit
			case "tab", "down":
				m.setupFocusIndex++
				if m.setupFocusIndex >= len(m.setupInputs) {
					m.setupFocusIndex = 0
				}
				for i := range m.setupInputs {
					if i == m.setupFocusIndex {
						m.setupInputs[i].Focus()
					} else {
						m.setupInputs[i].Blur()
					}
				}
			case "shift+tab", "up":
				m.setupFocusIndex--
				if m.setupFocusIndex < 0 {
					m.setupFocusIndex = len(m.setupInputs) - 1
				}
				for i := range m.setupInputs {
					if i == m.setupFocusIndex {
						m.setupInputs[i].Focus()
					} else {
						m.setupInputs[i].Blur()
					}
				}
			case "enter":
				// Validation et sauvegarde
				m.gitlabURL = strings.TrimSpace(m.setupInputs[0].Value())
				m.gitlabToken = strings.TrimSpace(m.setupInputs[1].Value())
				m.projectID = strings.TrimSpace(m.setupInputs[2].Value())

				if m.gitlabURL == "" || m.gitlabToken == "" || m.projectID == "" {
					m.err = fmt.Errorf("tous les champs sont requis")
					return m, nil
				}

				// Valide l'URL
				if _, err := url.ParseRequestURI(m.gitlabURL); err != nil {
					m.err = fmt.Errorf("URL invalide")
					return m, nil
				}

				m.state = stateValidating
				m.loading = "Validation de la configuration..."
				return m, tea.Batch(m.spinner.Tick, validateConfig(m.gitlabURL, m.gitlabToken, m.projectID))
			}

		case stateValidationSuccess:
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "enter", " ":
				// Passe directement au menu
				m.state = stateMenu
				m.menuCursor = 0
				return m, nil
			}

		case stateMenu:
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "up", "k":
				if m.menuCursor > 0 {
					m.menuCursor--
				}
			case "down", "j":
				if m.menuCursor < 4 {
					m.menuCursor++
				}
			case "enter", " ":
				switch m.menuCursor {
				case 0: // Ajouter un ticket
					m.state = stateTicketInput
					m.ticketInput.SetValue("")
					m.ticketInput.Focus()
				case 1: // Voir tous les commits
					if len(m.allCommits) == 0 {
						m.err = fmt.Errorf("aucun commit récupéré. Ajoutez d'abord un ticket")
					} else {
						m.state = stateCommitView
						m.buildCommitsTable()
					}
				case 2: // Nouvelle session
					m.tickets = []TicketData{}
					m.searchedTickets = []string{}
					m.emptyTickets = []string{}
					m.allCommits = []Commit{}
					m.err = nil
				case 3: // Modifier la configuration
					m.state = stateSetup
					// Recharge les valeurs actuelles dans les inputs
					m.setupInputs[0].SetValue(m.gitlabURL)
					m.setupInputs[1].SetValue(m.gitlabToken)
					m.setupInputs[2].SetValue(m.projectID)
					m.setupFocusIndex = 0
					m.setupInputs[0].Focus()
					m.setupInputs[1].Blur()
					m.setupInputs[2].Blur()
					return m, textinput.Blink
				case 4: // Quitter
					return m, tea.Quit
				}
			case "1":
				m.state = stateTicketInput
				m.ticketInput.SetValue("")
				m.ticketInput.Focus()
			case "2":
				if len(m.allCommits) == 0 {
					m.err = fmt.Errorf("aucun commit récupéré")
				} else {
					m.state = stateCommitView
					m.buildCommitsTable()
				}
			case "3":
				m.tickets = []TicketData{}
				m.searchedTickets = []string{}
				m.emptyTickets = []string{}
				m.allCommits = []Commit{}
				m.err = nil
			case "4":
				m.state = stateSetup
				m.setupInputs[0].SetValue(m.gitlabURL)
				m.setupInputs[1].SetValue(m.gitlabToken)
				m.setupInputs[2].SetValue(m.projectID)
				m.setupFocusIndex = 0
				m.setupInputs[0].Focus()
				m.setupInputs[1].Blur()
				m.setupInputs[2].Blur()
				return m, textinput.Blink
			}

		case stateTicketInput:
			switch msg.String() {
			case "ctrl+c":
				return m, tea.Quit
			case "esc":
				m.state = stateMenu
				return m, nil
			case "enter":
				input := strings.TrimSpace(m.ticketInput.Value())
				if input == "" {
					m.err = fmt.Errorf("veuillez saisir un numéro de ticket")
					return m, nil
				}

				// Parse les tickets (séparés par espaces, virgules, ou les deux)
				input = strings.ReplaceAll(input, ",", " ")
				tickets := strings.Fields(input) // Split sur whitespace et filtre les vides

				if len(tickets) == 0 {
					m.err = fmt.Errorf("veuillez saisir au moins un numéro de ticket")
					return m, nil
				}

				// Lance toutes les recherches en parallèle
				m.state = stateLoading
				m.pendingSearches = len(tickets)
				m.totalSearches = len(tickets)
				m.loading = fmt.Sprintf("Recherche en cours... (0/%d)", m.totalSearches)

				var cmds []tea.Cmd
				cmds = append(cmds, m.spinner.Tick)
				for _, ticket := range tickets {
					ticket = strings.TrimSpace(ticket)
					if ticket != "" {
						cmds = append(cmds, searchCommits(m.gitlabURL, m.gitlabToken, m.projectID, ticket))
					}
				}

				return m, tea.Batch(cmds...)
			}

		case stateCommitView:
			// Gère les raccourcis AVANT de passer à la table
			key := msg.String()

			switch key {
			case "ctrl+c":
				return m, tea.Quit
			case "esc", "q", "m":
				m.state = stateMenu
				return m, nil
			case "c":
				// Toggle vers mode chronologique
				m.currentSortMode = sortChronological
				m.buildCommitsTable()
				return m, nil
			case "t":
				// Toggle vers mode par ticket
				m.currentSortMode = sortByTicket
				m.buildCommitsTable()
				return m, nil
			}

			// Pour toutes les autres touches (flèches, etc.), update la table
			m.commitsTable, cmd = m.commitsTable.Update(msg)
			m.selectedCommitIndex = m.commitsTable.Cursor()
			return m, cmd
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if m.state == stateCommitView && len(m.allCommits) > 0 {
			m.buildCommitsTable()
		}

	case spinner.TickMsg:
		if m.state == stateLoading || m.state == stateValidating {
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}

	case validationMsg:
		if msg.success {
			// Sauvegarde la config
			if err := saveConfig(m.gitlabURL, m.gitlabToken, m.projectID); err != nil {
				m.err = fmt.Errorf("erreur de sauvegarde: %v", err)
				m.state = stateSetup
				// Réinitialise le focus sur le premier input
				m.setupFocusIndex = 0
				for i := range m.setupInputs {
					if i == 0 {
						m.setupInputs[i].Focus()
					} else {
						m.setupInputs[i].Blur()
					}
				}
				return m, textinput.Blink
			} else {
				m.configValid = true
				m.configExists = true
				m.state = stateValidationSuccess
				m.err = nil
				// Lance le timer pour transition automatique
				return m, doAutoTransition()
			}
		} else {
			m.err = msg.err
			m.state = stateSetup
			// Réinitialise le focus sur le premier input
			m.setupFocusIndex = 0
			for i := range m.setupInputs {
				if i == 0 {
					m.setupInputs[i].Focus()
				} else {
					m.setupInputs[i].Blur()
				}
			}
			return m, textinput.Blink
		}

	case autoTransitionMsg:
		if m.state == stateValidationSuccess {
			m.state = stateMenu
			m.menuCursor = 0
		}
		return m, nil

	case searchMsg:
		m.pendingSearches--
		completed := m.totalSearches - m.pendingSearches
		m.loading = fmt.Sprintf("Recherche en cours... (%d/%d)", completed, m.totalSearches)

		// Ajoute le ticket à la liste des tickets recherchés
		m.searchedTickets = append(m.searchedTickets, msg.ticket)

		if msg.err != nil {
			// Erreur API - Continue même en cas d'erreur pour ce ticket
			if m.err == nil {
				m.err = fmt.Errorf("ticket %s: %v", msg.ticket, msg.err)
			} else {
				m.err = fmt.Errorf("%v; ticket %s: %v", m.err, msg.ticket, msg.err)
			}
			m.emptyTickets = append(m.emptyTickets, msg.ticket)
		} else if len(msg.commits) == 0 {
			// Aucun commit trouvé pour ce ticket
			m.emptyTickets = append(m.emptyTickets, msg.ticket)
		} else {
			// Succès : ajoute les commits
			for i := range msg.commits {
				msg.commits[i].Ticket = msg.ticket
			}
			m.allCommits = append(m.allCommits, msg.commits...)

			// Trie tous les commits par date
			sort.Slice(m.allCommits, func(i, j int) bool {
				return m.allCommits[i].CreatedAt.Before(m.allCommits[j].CreatedAt)
			})

			// Stocke le ticket avec commits
			m.tickets = append(m.tickets, TicketData{
				Number:  msg.ticket,
				Commits: msg.commits,
			})
		}

		// Quand toutes les recherches sont terminées
		if m.pendingSearches == 0 {
			if len(m.allCommits) > 0 {
				// Affiche directement les commits
				m.state = stateCommitView
				m.buildCommitsTable()
				// Efface les erreurs
				m.err = nil
			} else {
				// Aucun commit trouvé pour aucun ticket
				m.err = fmt.Errorf("aucun commit trouvé pour les tickets: %s", strings.Join(m.searchedTickets, ", "))
				m.state = stateMenu
			}
		}

		return m, nil
	}

	// Mise à jour des composants
	if m.state == stateSetup {
		if m.setupFocusIndex < len(m.setupInputs) {
			m.setupInputs[m.setupFocusIndex], cmd = m.setupInputs[m.setupFocusIndex].Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	if m.state == stateTicketInput {
		m.ticketInput, cmd = m.ticketInput.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

// Récupère la liste des commits à afficher selon le mode de tri
func (m model) getCommitsToDisplay() []Commit {
	if m.currentSortMode == sortChronological {
		return m.allCommits
	}

	// Mode par ticket : regroupe par ticket
	var commitsToDisplay []Commit
	for _, ticketData := range m.tickets {
		ticketCommits := make([]Commit, len(ticketData.Commits))
		copy(ticketCommits, ticketData.Commits)
		sort.Slice(ticketCommits, func(i, j int) bool {
			return ticketCommits[i].CreatedAt.Before(ticketCommits[j].CreatedAt)
		})
		commitsToDisplay = append(commitsToDisplay, ticketCommits...)
	}
	return commitsToDisplay
}

// Crée la table des commits
func (m *model) buildCommitsTable() {
	commitsToDisplay := m.getCommitsToDisplay()

	// Golden ratio : 62% pour la table, 38% pour les détails
	const goldenRatio = 0.618

	// Largeur pour la table (62% de l'écran)
	tableWidth := int(float64(m.width) * goldenRatio)
	if tableWidth < 80 {
		tableWidth = 80
	}

	// Largeur pour le panneau de détails (38% de l'écran)
	m.detailsPanelWidth = int(float64(m.width) * (1 - goldenRatio))
	if m.detailsPanelWidth < 40 {
		m.detailsPanelWidth = 40
	}

	// Calcul des largeurs de colonnes (avec espaces)
	fixedWidth := 3 + 7 + 15 + 10 + 8 // # + Ticket + Auteur + Date + spaces
	titleWidth := tableWidth - fixedWidth
	if titleWidth < 30 {
		titleWidth = 30
	}

	columns := []table.Column{
		{Title: "#", Width: 3},
		{Title: "Ticket", Width: 7},
		{Title: "Titre", Width: titleWidth},
		{Title: "Auteur", Width: 15},
		{Title: "Date", Width: 10},
	}

	var rows []table.Row
	for i, commit := range commitsToDisplay {
		// Tronque le titre si nécessaire
		title := commit.Title
		if len(title) > titleWidth-3 {
			title = title[:titleWidth-3] + "..."
		}

		// Tronque l'auteur si nécessaire
		author := commit.Author
		if len(author) > 13 {
			author = author[:13] + ".."
		}

		rows = append(rows, table.Row{
			fmt.Sprintf("%d", i+1),
			commit.Ticket,
			title,
			author,
			commit.CreatedAt.Format("2006-01-02"),
		})
	}

	// Hauteur adaptative (laisse de la place pour header, warning, shortcuts)
	tableHeight := m.height - 10
	if tableHeight < 10 {
		tableHeight = 10
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(tableHeight),
	)

	// Styles de table avec HAUTE VISIBILITÉ
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.ThickBorder()).
		BorderForeground(colorPrimary).
		BorderBottom(true).
		Bold(true).
		Underline(true).
		Foreground(colorPrimary)
	s.Selected = s.Selected.
		Foreground(lipgloss.AdaptiveColor{Light: "#000000", Dark: "#FFFFFF"}). // Noir sur fond clair, Blanc sur fond foncé
		Background(colorHighlight).
		Bold(true).
		Underline(true)

	t.SetStyles(s)
	m.commitsTable = t
}

// Affiche les détails du commit sélectionné
func (m model) formatCommitDetails() string {
	commitsToDisplay := m.getCommitsToDisplay()
	if m.selectedCommitIndex < 0 || m.selectedCommitIndex >= len(commitsToDisplay) {
		style := detailsPanelStyle.Copy().Width(m.detailsPanelWidth - 4)
		return style.Render(subtitleStyle.Render("Aucun commit"))
	}

	commit := commitsToDisplay[m.selectedCommitIndex]

	// Largeur utile (panel width - bordures - padding)
	contentWidth := m.detailsPanelWidth - 6
	if contentWidth < 20 {
		contentWidth = 20
	}

	var b strings.Builder

	// Header
	b.WriteString(titleStyle.Render(fmt.Sprintf("Commit #%d", m.selectedCommitIndex+1)))
	b.WriteString("\n\n")

	// Ticket
	b.WriteString(subtitleStyle.Render("Ticket: "))
	b.WriteString(infoStyle.Render(commit.Ticket))
	b.WriteString("\n\n")

	// Titre (wrap dynamique)
	b.WriteString(subtitleStyle.Render("Titre:"))
	b.WriteString("\n")
	title := commit.Title
	for len(title) > contentWidth {
		b.WriteString(title[:contentWidth])
		b.WriteString("\n")
		title = title[contentWidth:]
	}
	b.WriteString(title)
	b.WriteString("\n\n")

	// Auteur (tronqué si nécessaire)
	author := commit.Author
	maxAuthorLen := contentWidth - 8 // "Auteur: " = 8 chars
	if len(author) > maxAuthorLen && maxAuthorLen > 3 {
		author = author[:maxAuthorLen-2] + ".."
	}
	b.WriteString(subtitleStyle.Render("Auteur: "))
	b.WriteString(author)
	b.WriteString("\n")

	// Date
	b.WriteString(subtitleStyle.Render("Date:   "))
	b.WriteString(commit.CreatedAt.Format("02/01/06 15:04"))
	b.WriteString("\n\n")

	// Hash complet (wrap si nécessaire)
	b.WriteString(subtitleStyle.Render("Hash:"))
	b.WriteString("\n")
	hash := commit.ID
	// Wrap le hash sur plusieurs lignes si nécessaire (40 chars)
	if len(hash) > contentWidth && contentWidth > 20 {
		for len(hash) > contentWidth {
			b.WriteString(hashStyle.Render(hash[:contentWidth]))
			b.WriteString("\n")
			hash = hash[contentWidth:]
		}
		b.WriteString(hashStyle.Render(hash))
	} else {
		b.WriteString(hashStyle.Render(hash))
	}
	b.WriteString("\n\n")

	// Commande git (wrap si le panneau est trop étroit)
	b.WriteString(subtitleStyle.Render("Commande:"))
	b.WriteString("\n")
	cmd := "git cherry-pick " + commit.ID
	if len(cmd) > contentWidth && contentWidth > 20 {
		b.WriteString(successStyle.Render("git cherry-pick"))
		b.WriteString("\n")
		b.WriteString(hashStyle.Render(commit.ID))
	} else {
		b.WriteString(successStyle.Render(cmd))
	}

	style := detailsPanelStyle.Copy().Width(m.detailsPanelWidth - 4)
	return style.Render(b.String())
}

func (m model) View() string {
	var s string

	switch m.state {
	case stateSetup:
		// Logo miniature
		miniLogo := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#C00060", Dark: "#FF1493"}).
			Bold(true).
			Width(m.width).
			Align(lipgloss.Center).
			Render("CHERRY CHERRY")

		// Ligne de séparation
		separatorLine := strings.Repeat("─", 40)
		separator := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#0050C0", Dark: "#61AFEF"}).
			Width(m.width).
			Align(lipgloss.Center).
			Bold(true).
			Render(separatorLine)

		// Titre centré
		title := lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true).
			Underline(true).
			Width(m.width).
			Align(lipgloss.Center).
			Render("[=] CONFIGURATION")

		// Sous-titre centré
		subtitle := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#1A1A1A", Dark: "#FFFFFF"}).
			Width(m.width).
			Align(lipgloss.Center).
			Bold(true).
			Render("Configurez vos credentials GitLab")

		var inputs []string
		labels := []string{"URL GitLab:", "Token d'accès:", "Projet (ID ou chemin):"}

		for i, label := range labels {
			var style lipgloss.Style
			if i == m.setupFocusIndex {
				style = lipgloss.NewStyle().Foreground(colorSuccess).Bold(true)
			} else {
				style = lipgloss.NewStyle().Foreground(colorMuted)
			}
			inputs = append(inputs, style.Render(label))
			inputs = append(inputs, m.setupInputs[i].View())
			if i < len(labels)-1 {
				inputs = append(inputs, "")
			}
		}

		// Cadre autour du formulaire
		formBox := lipgloss.NewStyle().
			Width(50).
			Align(lipgloss.Left).
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorPrimary).
			Padding(1, 2).
			Render(lipgloss.JoinVertical(lipgloss.Left, inputs...))

		// Centrer le formulaire
		centeredForm := lipgloss.NewStyle().
			Width(m.width).
			Align(lipgloss.Center).
			Render(formBox)

		// Bouton centré
		buttonText := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#000000"}).
			Background(colorSuccess).
			Bold(true).
			Padding(0, 2).
			Render("Entrée: Sauvegarder et tester")

		button := lipgloss.NewStyle().
			Width(m.width).
			Align(lipgloss.Center).
			Render(buttonText)

		var help string
		if m.configValid {
			help = lipgloss.NewStyle().
				Foreground(lipgloss.AdaptiveColor{Light: "#5A5A5A", Dark: "#AAAAAA"}).
				Width(m.width).
				Align(lipgloss.Center).
				Bold(true).
				Render("Tab: Champ suivant | Entrée: Valider | Esc: Annuler | Ctrl+C: Quitter")
		} else {
			help = lipgloss.NewStyle().
				Foreground(lipgloss.AdaptiveColor{Light: "#5A5A5A", Dark: "#AAAAAA"}).
				Width(m.width).
				Align(lipgloss.Center).
				Bold(true).
				Render("Tab: Champ suivant | Entrée: Valider | Ctrl+C: Quitter")
		}

		var errMsg string
		if m.err != nil {
			errMsg = "\n" + lipgloss.NewStyle().
				Width(m.width).
				Align(lipgloss.Center).
				Render(errorStyle.Render("⚠ "+m.err.Error())) + "\n"
			m.err = nil
		}

		s = lipgloss.JoinVertical(
			lipgloss.Center,
			miniLogo,
			"",
			separator,
			"",
			title,
			"",
			subtitle,
			"",
			"",
			centeredForm,
			"",
			button,
			errMsg,
			"",
			help,
		)

	case stateValidating:
		// Logo miniature
		miniLogo := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#C00060", Dark: "#FF1493"}).
			Bold(true).
			Width(m.width).
			Align(lipgloss.Center).
			Render("CHERRY CHERRY")

		// Message de validation centré
		loadingMsg := lipgloss.NewStyle().
			Foreground(colorPrimary).
			Width(m.width).
			Align(lipgloss.Center).
			Bold(true).
			Render(m.spinner.View() + " " + m.loading)

		s = lipgloss.JoinVertical(
			lipgloss.Center,
			miniLogo,
			"",
			"",
			loadingMsg,
		)

	case stateValidationSuccess:
		// Logo miniature
		miniLogo := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#C00060", Dark: "#FF1493"}).
			Bold(true).
			Width(m.width).
			Align(lipgloss.Center).
			Render("CHERRY CHERRY")

		// Ligne de séparation
		separatorLine := strings.Repeat("─", 40)
		separator := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#0050C0", Dark: "#61AFEF"}).
			Width(m.width).
			Align(lipgloss.Center).
			Bold(true).
			Render(separatorLine)

		// Titre de succès centré
		title := lipgloss.NewStyle().
			Foreground(colorSuccess).
			Bold(true).
			Underline(true).
			Width(m.width).
			Align(lipgloss.Center).
			Render("[✓] CONFIGURATION VALIDÉE")

		// Informations dans un cadre
		infoLines := []string{
			lipgloss.NewStyle().Foreground(colorText).Bold(true).Render("GitLab: ") +
				lipgloss.NewStyle().Foreground(colorPrimary).Render(m.gitlabURL),
			lipgloss.NewStyle().Foreground(colorText).Bold(true).Render("Projet: ") +
				lipgloss.NewStyle().Foreground(colorPrimary).Render(m.projectID),
			"",
			successStyle.Render("[✓] Connexion à l'API GitLab réussie"),
			successStyle.Render("[✓] Token validé"),
			successStyle.Render("[✓] Projet trouvé"),
			successStyle.Render("[✓] Configuration sauvegardée"),
		}

		infoBox := lipgloss.NewStyle().
			Width(50).
			Align(lipgloss.Left).
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorSuccess).
			Padding(1, 2).
			Render(lipgloss.JoinVertical(lipgloss.Left, infoLines...))

		centeredInfo := lipgloss.NewStyle().
			Width(m.width).
			Align(lipgloss.Center).
			Render(infoBox)

		// Aide centrée
		help := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#5A5A5A", Dark: "#AAAAAA"}).
			Width(m.width).
			Align(lipgloss.Center).
			Bold(true).
			Render("Entrée: Continuer | Passage automatique dans 2s...")

		s = lipgloss.JoinVertical(
			lipgloss.Center,
			miniLogo,
			"",
			separator,
			"",
			title,
			"",
			"",
			centeredInfo,
			"",
			"",
			help,
		)

	case stateMenu:
		// Art ASCII Cherry Cherry - Alignement parfait
		asciiArt := `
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
`
		// Couleur cherry adaptative - CENTRÉ
		cherryArtStyle := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#C00060", Dark: "#FF1493"}).
			Bold(true).
			Width(m.width).
			Align(lipgloss.Center)
		art := cherryArtStyle.Render(asciiArt)

		// Ligne de séparation VISIBLE sous le logo
		separatorLine := strings.Repeat("─", 50)
		separator := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#0050C0", Dark: "#61AFEF"}).
			Width(m.width).
			Align(lipgloss.Center).
			Bold(true).
			Render(separatorLine)

		// Sous-titre avec couleur TRÈS lisible et plus contrasté
		subtitleText := fmt.Sprintf("Assistant de recherche de commits • %d ticket(s) recherché(s) • %d commit(s)", len(m.searchedTickets), len(m.allCommits))
		subtitle := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#1A1A1A", Dark: "#FFFFFF"}). // Noir profond / Blanc pur
			Width(m.width).
			Align(lipgloss.Center).
			Bold(true).
			Render(subtitleText)

		// Items de menu avec SYMBOLES ASCII (compatibilité maximale)
		menuItems := []string{
			"[+]  1. Ajouter un ticket",
			"[*]  2. Voir tous les commits",
			"[~]  3. Nouvelle session (clear)",
			"[=]  4. Modifier la configuration",
			"[x]  5. Quitter",
		}

		// Style pour items de menu NON sélectionnés - plus lisible
		menuItemStyleReadable := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#3A3A3A", Dark: "#CCCCCC"}). // Gris foncé / Gris très clair
			Padding(0, 3)

		// Style pour item SÉLECTIONNÉ - très visible avec bordure
		selectedMenuItemStyleReadable := lipgloss.NewStyle().
			Padding(0, 3).
			Foreground(lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#000000"}). // Blanc / Noir (inversé)
			Background(colorSuccess). // Fond vert
			Bold(true)

		// Construction du menu avec ESPACEMENT vertical
		var menuLines []string
		for i, item := range menuItems {
			if i == m.menuCursor {
				menuLines = append(menuLines, "  "+selectedMenuItemStyleReadable.Render(item))
			} else {
				menuLines = append(menuLines, "  "+menuItemStyleReadable.Render(item))
			}
			// Ajouter ligne vide entre items pour respiration
			if i < len(menuItems)-1 {
				menuLines = append(menuLines, "")
			}
		}
		menuContent := strings.Join(menuLines, "\n")

		// Créer un CADRE net autour du menu
		menuBlockWidth := 45 // Largeur du bloc de menu
		menuWithBorder := lipgloss.NewStyle().
			Width(menuBlockWidth).
			Align(lipgloss.Left).
			Border(lipgloss.DoubleBorder()). // Bordure double pour netteté
			BorderForeground(lipgloss.AdaptiveColor{Light: "#0050C0", Dark: "#61AFEF"}).
			Padding(1, 2).
			Render(menuContent)

		// Centrer ce bloc sur l'écran
		menuBox := lipgloss.NewStyle().
			Width(m.width).
			Align(lipgloss.Center).
			Render(menuWithBorder)

		// Aide centrée avec couleur plus visible
		help := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#5A5A5A", Dark: "#AAAAAA"}). // Plus lisible
			Width(m.width).
			Align(lipgloss.Center).
			Bold(true).
			Render("↑↓: Naviguer | Entrée: Sélectionner | Q: Quitter")

		var errMsg string
		if m.err != nil {
			errMsg = "\n" + lipgloss.NewStyle().
				Width(m.width).
				Align(lipgloss.Center).
				Render(errorStyle.Render("⚠ "+m.err.Error())) + "\n"
			m.err = nil
		}

		s = lipgloss.JoinVertical(
			lipgloss.Center,
			art,
			"",
			separator,
			"",
			subtitle,
			"",
			"",
			menuBox,
			"",
			errMsg,
			"",
			help,
		)

	case stateTicketInput:
		// Logo miniature CHERRY CHERRY en haut
		miniLogo := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#C00060", Dark: "#FF1493"}).
			Bold(true).
			Width(m.width).
			Align(lipgloss.Center).
			Render("CHERRY CHERRY")

		// Ligne de séparation
		separatorLine := strings.Repeat("─", 40)
		separator := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#0050C0", Dark: "#61AFEF"}).
			Width(m.width).
			Align(lipgloss.Center).
			Bold(true).
			Render(separatorLine)

		// Titre centré et très visible
		title := lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true).
			Underline(true).
			Width(m.width).
			Align(lipgloss.Center).
			MarginBottom(1).
			Render("[+] NOUVEAU TICKET")

		// Sous-titre centré et lisible
		subtitle := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#1A1A1A", Dark: "#FFFFFF"}).
			Width(m.width).
			Align(lipgloss.Center).
			Bold(true).
			Render("Entrez le numéro du ticket à rechercher")

		// Champ de saisie dans un cadre
		inputLabel := lipgloss.NewStyle().
			Foreground(colorText).
			Bold(true).
			Render("Numéro de ticket:")

		inputField := m.ticketInput.View()

		inputContent := lipgloss.JoinVertical(
			lipgloss.Left,
			inputLabel,
			"",
			inputField,
		)

		// Cadre autour du champ avec bordure double
		inputBox := lipgloss.NewStyle().
			Width(40).
			Align(lipgloss.Left).
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorSuccess).
			Padding(1, 2).
			Render(inputContent)

		// Centrer le cadre sur l'écran
		centeredInputBox := lipgloss.NewStyle().
			Width(m.width).
			Align(lipgloss.Center).
			Render(inputBox)

		// Aide visible et centrée
		help := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#5A5A5A", Dark: "#AAAAAA"}).
			Width(m.width).
			Align(lipgloss.Center).
			Bold(true).
			Render("Entrée: Rechercher | Esc: Retour au menu")

		var errMsg string
		if m.err != nil {
			errMsg = "\n" + lipgloss.NewStyle().
				Width(m.width).
				Align(lipgloss.Center).
				Render(errorStyle.Render("⚠ "+m.err.Error())) + "\n"
			m.err = nil
		}

		s = lipgloss.JoinVertical(
			lipgloss.Center,
			miniLogo,
			"",
			separator,
			"",
			title,
			"",
			subtitle,
			"",
			"",
			centeredInputBox,
			errMsg,
			"",
			help,
		)

	case stateLoading:
		// Logo miniature
		miniLogo := lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#C00060", Dark: "#FF1493"}).
			Bold(true).
			Width(m.width).
			Align(lipgloss.Center).
			Render("CHERRY CHERRY")

		// Message de chargement centré et visible
		loadingMsg := lipgloss.NewStyle().
			Foreground(colorPrimary).
			Width(m.width).
			Align(lipgloss.Center).
			Bold(true).
			Render(m.spinner.View() + " " + m.loading)

		s = lipgloss.JoinVertical(
			lipgloss.Center,
			miniLogo,
			"",
			"",
			loadingMsg,
		)

	case stateCommitView:
		// Barre de statut du haut
		var sortIcon, sortText string
		if m.currentSortMode == sortChronological {
			sortIcon = "📅"
			sortText = "Chronologique"
		} else {
			sortIcon = "🎫"
			sortText = "Par ticket"
		}

		statusBar := lipgloss.JoinHorizontal(
			lipgloss.Left,
			successStyle.Render(fmt.Sprintf(" 📋 %d commits ", len(m.allCommits))),
			subtitleStyle.Render(" │ "),
			infoStyle.Render(fmt.Sprintf("🎫 %d tickets ", len(m.searchedTickets))),
			subtitleStyle.Render(" │ "),
			warningStyle.Render(fmt.Sprintf("%s %s ", sortIcon, sortText)),
		)

		// Warning pour tickets vides (compact)
		var warningBar string
		if len(m.emptyTickets) > 0 {
			warningBar = warningStyle.Render(fmt.Sprintf(" ⚠ Tickets sans commits: %s ", strings.Join(m.emptyTickets, ", ")))
		}

		// Panneau table (62% golden ratio)
		tablePanel := m.commitsTable.View()

		// Panneau détails (38% golden ratio)
		detailsPanel := m.formatCommitDetails()

		// Layout horizontal harmonieux selon le golden ratio
		mainContent := lipgloss.JoinHorizontal(
			lipgloss.Top,
			tablePanel,
			" ", // Espace minimal entre panneaux
			detailsPanel,
		)

		// Barre de raccourcis en bas (avec mode actif)
		var chronoShortcut, ticketShortcut string
		if m.currentSortMode == sortChronological {
			chronoShortcut = activeButtonStyle.Render(" [c] Chronologique ")
			ticketShortcut = buttonStyle.Render(" [t] Par ticket ")
		} else {
			chronoShortcut = buttonStyle.Render(" [c] Chronologique ")
			ticketShortcut = activeButtonStyle.Render(" [t] Par ticket ")
		}

		shortcuts := lipgloss.JoinHorizontal(
			lipgloss.Left,
			buttonStyle.Render(" ↑↓ "),
			chronoShortcut,
			ticketShortcut,
			buttonStyle.Render(" [m] Menu "),
			buttonStyle.Render(" [q] Quitter "),
		)

		// Assemblage vertical
		parts := []string{
			statusBar,
		}
		if warningBar != "" {
			parts = append(parts, warningBar)
		}
		parts = append(parts, "", mainContent, "", shortcuts)

		s = lipgloss.JoinVertical(lipgloss.Left, parts...)
	}

	return "\n" + s + "\n"
}

// Commandes asynchrones
func validateConfig(gitlabURL, token, projectID string) tea.Cmd {
	return func() tea.Msg {
		encodedProjectID := encodeProjectID(projectID)
		url := fmt.Sprintf("%s/api/v4/projects/%s", gitlabURL, encodedProjectID)

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return validationMsg{success: false, err: fmt.Errorf("erreur de requête: %v", err)}
		}

		req.Header.Set("PRIVATE-TOKEN", token)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return validationMsg{success: false, err: fmt.Errorf("erreur de connexion: %v", err)}
		}
		defer resp.Body.Close()

		if resp.StatusCode == 401 {
			return validationMsg{success: false, err: fmt.Errorf("token invalide")}
		}

		if resp.StatusCode == 404 {
			return validationMsg{success: false, err: fmt.Errorf("projet non trouvé (ID: %s)", projectID)}
		}

		if resp.StatusCode != 200 {
			body, _ := io.ReadAll(resp.Body)
			return validationMsg{success: false, err: fmt.Errorf("erreur API (%d): %s", resp.StatusCode, string(body))}
		}

		return validationMsg{success: true}
	}
}

func saveConfig(gitlabURL, token, projectID string) error {
	content := fmt.Sprintf(`# Configuration GitLab Cherry Picker
# Généré automatiquement le %s

GITLAB_URL=%s
GITLAB_TOKEN=%s
PROJECT_ID=%s
`, time.Now().Format("2006-01-02 15:04:05"), gitlabURL, token, projectID)

	return os.WriteFile(".env", []byte(content), 0600)
}

func searchCommits(gitlabURL, token, projectID, ticketNumber string) tea.Cmd {
	return func() tea.Msg {
		encodedProjectID := encodeProjectID(projectID)
		url := fmt.Sprintf("%s/api/v4/projects/%s/repository/commits?ref_name=develop&per_page=100",
			gitlabURL, encodedProjectID)

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return searchMsg{ticket: ticketNumber, err: err}
		}

		req.Header.Set("PRIVATE-TOKEN", token)

		client := &http.Client{Timeout: 30 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return searchMsg{ticket: ticketNumber, err: fmt.Errorf("erreur de connexion: %v", err)}
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			body, _ := io.ReadAll(resp.Body)
			return searchMsg{ticket: ticketNumber, err: fmt.Errorf("erreur API (%d): %s", resp.StatusCode, string(body))}
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return searchMsg{ticket: ticketNumber, err: err}
		}

		var allCommits []Commit
		if err := json.Unmarshal(body, &allCommits); err != nil {
			return searchMsg{ticket: ticketNumber, err: fmt.Errorf("erreur de parsing JSON: %v", err)}
		}

		// Filtre les commits
		var filtered []Commit
		for _, commit := range allCommits {
			if strings.Contains(commit.Title, ticketNumber) && !strings.HasPrefix(commit.Title, "Merge") {
				filtered = append(filtered, commit)
			}
		}

		// Si aucun commit trouvé, retourne un résultat vide (pas d'erreur)
		// L'erreur sera gérée dans le handler
		return searchMsg{ticket: ticketNumber, commits: filtered}
	}
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Erreur: %v\n", err)
		os.Exit(1)
	}
}
