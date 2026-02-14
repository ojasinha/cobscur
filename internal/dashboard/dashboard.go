package dashboard

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ojasinha/cobscur/internal/logger"
	"github.com/ojasinha/cobscur/internal/proxy"
)

type tickMsg time.Time

type Model struct {
	server   *proxy.Server
	spinner  spinner.Model
	quitting bool
	width    int
	height   int
}

func New(server *proxy.Server) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("63"))

	return Model{
		server:  server,
		spinner: s,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		tickCmd(),
	)
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		return m, tickCmd()

	default:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return "\nShutting down...\n"
	}

	// Styles
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("15")).
		Background(lipgloss.Color("63")).
		Padding(0, 1).
		MarginBottom(1)

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(1, 2).
		Width(42).
		MarginTop(1)

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Width(28)

	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("15")).
		Bold(true)

	metricStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("63")).
		Bold(true)

	dangerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("196")).
		Bold(true)

	successStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("10")).
		Bold(true)

	warningStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("214")).
		Bold(true)

	// Get stats
	cfg := m.server.GetConfig()
	totalRequests, blockedTrackers := m.server.GetRequestStats()
	logSummary := m.server.GetLoggerSummary()

	// Header
	header := titleStyle.Render("COBSCUR")

	// Status section
	statusLines := []string{
		labelStyle.Render("Port:") + " " + valueStyle.Render(cfg.Port),
		labelStyle.Render("Privacy Level:") + " " + valueStyle.Render(string(cfg.PrivacyLevel)),
	}
	statusBox := boxStyle.Render(strings.Join(statusLines, "\n"))

	// Metrics section
	var blockedPercent float64
	if totalRequests > 0 {
		blockedPercent = float64(blockedTrackers) / float64(totalRequests) * 100
	}

	metricsLines := []string{
		labelStyle.Render("Total Requests:") + " " + metricStyle.Render(fmt.Sprintf("%d", totalRequests)),
		labelStyle.Render("Blocked Trackers:") + " " + dangerStyle.Render(fmt.Sprintf("%d", blockedTrackers)),
		labelStyle.Render("Allowed Requests:") + " " + successStyle.Render(fmt.Sprintf("%d", logSummary["allowed_requests"])),
		labelStyle.Render("Headers Stripped:") + " " + valueStyle.Render(fmt.Sprintf("%d", logSummary["headers_stripped"])),
		"",
		labelStyle.Render("Block Rate:") + " " + valueStyle.Render(fmt.Sprintf("%.1f%%", blockedPercent)),
	}
	metricsBox := boxStyle.Render(strings.Join(metricsLines, "\n"))

	// Privacy features section
	featuresLines := []string{
		m.renderFeature("Block Trackers", cfg.BlockTrackers),
		m.renderFeature("Strip User Agent", cfg.StripUserAgent),
		m.renderFeature("Remove Tracking Headers", cfg.RemoveTrackingHeaders),
		m.renderFeature("Generalize Language", cfg.GeneralizeLanguage),
		m.renderFeature("Simplify Encoding", cfg.SimplifyEncoding),
	}
	featuresBox := boxStyle.Render(strings.Join(featuresLines, "\n"))

	// Left column
	leftColumn := lipgloss.JoinVertical(
		lipgloss.Left,
		statusBox,
		metricsBox,
		featuresBox,
	)

	// Calculate left column height for alignment
	leftColumnHeight := lipgloss.Height(leftColumn)

	// Logs section (right side)
	logBoxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(1, 2).
		Width(70).
		Height(leftColumnHeight - 3).
		MarginTop(1).
		MarginLeft(2)

	logTitleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("63")).
		Bold(true).
		MarginBottom(1)

	logs := m.server.GetRecentLogs(20)
	logLines := []string{logTitleStyle.Render("RECENT ACTIVITY")}

	if len(logs) == 0 {
		logLines = append(logLines, lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Render("Waiting for requests..."))
	} else {
		for i := len(logs) - 1; i >= 0; i-- {
			event, ok := logs[i].(logger.PrivacyEvent)
			if !ok {
				continue
			}

			timestamp := event.Timestamp.Format("15:04:05")
			timeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

			var logLine string
			switch event.EventType {
			case "blocked_tracker":
				trackerType := event.TrackerType
				if trackerType == "" {
					trackerType = "Tracker"
				}
				logLine = timeStyle.Render(timestamp) + " " + dangerStyle.Render("BLOCKED") + " " + trackerType

			case "allowed_request":
				url := m.truncateURL(event.URL, 45)
				logLine = timeStyle.Render(timestamp) + " " + successStyle.Render("ALLOWED") + " " + url

			case "stripped_headers":
				url := m.truncateURL(event.URL, 40)
				logLine = timeStyle.Render(timestamp) + " " + warningStyle.Render("STRIPPED") + " " + url
			}

			if logLine != "" {
				logLines = append(logLines, logLine)
			}
		}
	}

	logsBox := logBoxStyle.Render(strings.Join(logLines, "\n"))

	// Combine left and right columns
	mainContent := lipgloss.JoinHorizontal(
		lipgloss.Top,
		leftColumn,
		logsBox,
	)

	// Help section
	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		MarginTop(1)
	help := helpStyle.Render("Press 'q' or Ctrl+C to quit")

	// Layout
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		mainContent,
		help,
	)

	return "\n" + content + "\n"
}

func (m Model) renderFeature(name string, enabled bool) string {
	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Width(28)

	enabledStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("10"))

	disabledStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))

	status := "OFF"
	statusStyle := disabledStyle
	if enabled {
		status = "ON"
		statusStyle = enabledStyle
	}

	return labelStyle.Render(name+":") + " " + statusStyle.Render(status)
}

func (m Model) truncateURL(url string, maxLen int) string {
	if len(url) <= maxLen {
		return url
	}
	return url[:maxLen-3] + "..."
}

func Run(server *proxy.Server) error {
	p := tea.NewProgram(New(server), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
