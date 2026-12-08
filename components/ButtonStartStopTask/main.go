package ButtonStartStop

import (
	"goLogMyTime/store"
	"goLogMyTime/types"
	"goLogMyTime/utils"

	tea "charm.land/bubbletea/v2"
	zone "github.com/lrstanley/bubblezone/v2"
)

type Model struct {
	Store    *store.RootStore
	Ticket   string
	IdPrefix string
}

func (m *Model) getZone() types.Zone {
	return types.Zone(m.IdPrefix + m.Ticket)
}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.MouseClickMsg:
		if utils.IsLeftClickInBoundsOf(m.getZone(), msg) {
			m.Store.Task.TaskToggleState(m.Ticket)
		}
	}

	return nil
}

func (m *Model) View() tea.View {
	isActive := m.Store.Task.IsTaskStarted(m.Ticket)
	label := "start"
	if isActive {
		label = "stop"
	}
	style := m.Store.Ui.Style.GetStartStopButtonStyle(isActive)

	return tea.NewView(zone.Mark(
		string(m.getZone()),
		style.Render(label),
	))
}
