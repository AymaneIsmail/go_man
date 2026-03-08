package model

import (
	"github.com/AymaneIsmail/go_man/internal/storage"
	"github.com/AymaneIsmail/go_man/internal/tui"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

type Pane int

const (
	SidebarPane Pane = iota
	EditorPane
	ViewerPane
)

// AppModel is the root model that holds the entire application state
type AppModel struct {
	width  int
	height int
	focus  Pane       // which pane currently has focus
	keys   tui.KeyMap // keyboard shortcuts
	cursor int        // selected item index in the sidebar

	// Hardcoded data for M1 — will be replaced by storage in M5
	collections []storage.Collection
}

// New returns the initial model with hardcoded demo data
func New() AppModel {
	return AppModel{
		focus: SidebarPane,
		keys:  tui.DefaultKeys(),
		collections: []storage.Collection{
			{
				ID:   "1",
				Name: "My API",
				Requests: []storage.Request{
					{ID: "1", Name: "Get users", Method: "GET", URL: "https://api.example.com/users"},
					{ID: "2", Name: "Post login", Method: "POST", URL: "https://api.example.com/login"},
				},
			},
		},
	}
}

// Init is called once at startup by Bubble Tea
func (m AppModel) Init() tea.Cmd {
	return nil
}

// Update receives events and returns the updated model
func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.Tab):
			m.focus = (m.focus + 1) % 3
		case key.Matches(msg, m.keys.Up):
			if m.focus == SidebarPane && m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, m.keys.Down):
			if m.focus == SidebarPane {
				total := 0
				for _, c := range m.collections {
					total += len(c.Requests)
				}
				if m.cursor < total-1 {
					m.cursor++
				}
			}
		}
	}
	return m, nil
}

// View builds the full string rendered in the terminal
func (m AppModel) View() string {
	right := tui.SplitVertical(m.renderEditor(), m.renderViewer())
	return tui.SplitHorizontal(m.renderSidebar(), right)
}

func (m AppModel) renderSidebar() string {
	content := tui.TitleStyle.Render("Collections") + "\n\n"
	i := 0
	for _, col := range m.collections {
		content += col.Name + "\n"
		for _, req := range col.Requests {
			cursor := "  "
			if i == m.cursor {
				cursor = "> "
			}
			content += "  " + cursor + req.Method + " " + req.Name + "\n"
			i++
		}
	}
	style := tui.PanelStyle
	if m.focus == SidebarPane {
		style = tui.FocusedPanelStyle
	}
	return style.Width(30).Height(m.height - 4).Render(content)
}

func (m AppModel) renderEditor() string {
	content := tui.TitleStyle.Render("Request Editor") + "\n\n"
	content += "Method : GET\n"
	content += "URL    : https://api.example.com/users\n"
	content += "Headers: Content-Type: application/json\n"
	content += "Body   : (empty)\n"
	style := tui.PanelStyle
	if m.focus == EditorPane {
		style = tui.FocusedPanelStyle
	}
	return style.Width(m.width - 34).Height(m.height/2 - 2).Render(content)
}

func (m AppModel) renderViewer() string {
	content := tui.TitleStyle.Render("Response") + "\n\n"
	content += "Status : 200 OK (124ms)\n\n"
	content += `{ "id": 1, "name": "Alice" }`
	style := tui.PanelStyle
	if m.focus == ViewerPane {
		style = tui.FocusedPanelStyle
	}
	return style.Width(m.width - 34).Height(m.height/2 - 2).Render(content)
}
