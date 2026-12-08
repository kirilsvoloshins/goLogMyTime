package ButtonCreateStartStop

import (
	"goLogMyTime/common/globals"
	"goLogMyTime/store"
	"goLogMyTime/utils"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"
)

type Model struct {
	Store *store.RootStore
}

func (m *Model) Update(msg tea.Msg) (*Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.MouseClickMsg:
		if utils.IsLeftClickInBoundsOf(globals.ZoneCreateStartStop, msg) &&
			m.Store.Task.TaskToggleStateIfValid() == globals.TASK_GOT_STOPPED {
			cmd = globals.FocusZone(globals.ZoneTextInputTask)
		}
	}

	return m, cmd
}

func (m *Model) View() tea.View {
	label, style := m.getButtonStyle()

	return tea.NewView(zone.Mark(
		globals.ZoneCreateStartStop,
		style.Render(label),
	))
}

func (m *Model) getButtonStyle() (string, lipgloss.Style) {
	switch m.Store.Ui.GetTaskInputBox().State {
	case globals.TASK_ACTIVE:
		return "stop", m.Store.Ui.Style.ButtonActive
	case globals.TASK_INACTIVE:
		return "start", m.Store.Ui.Style.ButtonInactive
	case globals.TASK_VALID_NEW:
		return "create and start", m.Store.Ui.Style.ButtonInactive
	}

	return "input task and title", m.Store.Ui.Style.ButtonDisabled
}
