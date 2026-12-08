package HintsContextAware

import (
	"goLogMyTime/common/globals"
	"goLogMyTime/store"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type Model struct {
	Store *store.RootStore
	Width int
}

func (m *Model) Update(msg tea.Msg) (*Model, tea.Cmd) {
	return m, nil
}

func (m *Model) View() tea.View {
	return tea.NewView(
		m.Store.Ui.Style.HintsContextAware.
			Width(m.Width).
			Render(m.getContent()),
	)
}

const (
	hintExit                   = "ctrl+c = exit"
	hintUnfocusInput           = "esc = focus now doing"
	hintChangeColorTheme       = "t/T = theme"
	hintFocusShortcuts         = "1,2,3,4,5 = focus [section]"
	hintGoUp                   = "k,up = ↑ up"
	hintGoDown                 = "j,down = ↓ down"
	hintSwitchBetweenInputs    = "tab/shift+tab = ← → jump between inputs"
	hintStartStopTaskFromInput = "Enter = start/stop from valid input"
	hintToggleSelected         = "Enter/space = toggle task"
	hintFavoriteSelected       = "f = toggle favorite"
	hintNextDate               = "tab = → next date"
	hintPrevDate               = "shift+tab = ← prev date"
	hintFocusTaskInput         = "/ = focus task"
	hintFocusNotes             = "i = focus notes"
)

func (m *Model) getContent() string {
	zoneActive := m.Store.Ui.FocusedZone
	hasActiveTask := m.Store.Task.TaskActiveBox.IsActive

	hints := []string{}

	canFocusTaskInput := !hasActiveTask && (zoneActive != globals.ZoneTextInputTitle &&
		zoneActive != globals.ZoneTextInputTask &&
		zoneActive != globals.InteractiveSections.EmbeddedFile.Zone)

	if canFocusTaskInput {
		hints = append(hints, hintFocusTaskInput)
	}

	switch zoneActive {
	case globals.ZoneUnfocused:
		hints = append(hints, hintFocusNotes, hintFocusShortcuts, hintChangeColorTheme)
	case globals.InteractiveSections.NowDoing.Zone:
		hints = append(hints, hintStartStopTaskFromInput, hintFocusNotes, hintGoDown, hintFocusShortcuts, hintChangeColorTheme)
	case globals.ZoneTextInputTitle, globals.ZoneTextInputTask:
		if !hasActiveTask {
			hints = append(hints, hintSwitchBetweenInputs)
		}
		hints = append(hints, hintStartStopTaskFromInput)
	case globals.InteractiveSections.TasksRecent.Zone, globals.InteractiveSections.TasksFavorite.Zone:
		hints = append(hints, hintFocusNotes, hintToggleSelected, hintFavoriteSelected, hintGoUp, hintGoDown, hintFocusShortcuts, hintChangeColorTheme)
	case globals.InteractiveSections.TimeTable.Zone:
		hints = append(hints, hintFocusNotes, hintPrevDate, hintNextDate, hintGoUp, hintFocusShortcuts, hintChangeColorTheme)
	case globals.InteractiveSections.EmbeddedFile.Zone:
		hints = append(hints, hintUnfocusInput)
	}

	hints = append(hints, hintExit)

	return " " + strings.Join(hints, " • ")
}
