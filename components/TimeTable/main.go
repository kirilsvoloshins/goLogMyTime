package TimeTable

import (
	"fmt"
	"goLogMyTime/common/globals"
	"goLogMyTime/store"
	"goLogMyTime/types"
	"goLogMyTime/utils"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"
)

type Model struct {
	Store     *store.RootStore
	Zone      types.Zone
	Shortcut  types.SectionShortcut
	Width     int
	IsFocused bool
}

func (m *Model) Update(msg tea.Msg) (*Model, tea.Cmd) {
	switch msg := msg.(type) {
	case types.FocusZoneMsg:
		if types.Zone(msg) == m.Zone {
			m.IsFocused = true
		}

	case types.BlurZoneMsg:
		if types.Zone(msg) == m.Zone {
			m.IsFocused = false
		}

	case tea.MouseClickMsg:
		if utils.IsLeftClickInBoundsOf(globals.ZoneNextDate, msg) {
			m.Store.Ui.TimeTableChangeDateOffset(true)
		} else if utils.IsLeftClickInBoundsOf(globals.ZonePrevDate, msg) {
			m.Store.Ui.TimeTableChangeDateOffset(false)
		} else if utils.IsLeftClickInBoundsOf(globals.ZoneToggleMode, msg) {
			m.Store.Ui.TimeTableToggleAlignmentMode()
		}

	case tea.KeyPressMsg:
		if !m.IsFocused {
			break
		}

		prev := utils.IsShiftTabKeyMsg(msg)
		next := utils.IsTabKeyMsg(msg)

		if prev || next {
			m.Store.Ui.TimeTableChangeDateOffset(next)
		}
	}

	return m, nil
}

func (m *Model) View() tea.View {
	style := m.Store.Ui.Style
	recsBox := m.Store.Ui.TaskRecordsBox

	var sb strings.Builder

	if recsBox.HasRecords {
		paddedLines := getPaddedTimeTableLines(recsBox.TimeTableEntries)
		date := recsBox.Date
		prevDateAligned := time.Date(date.Year(), date.Month(), date.Day(), 10, 0, 0, 0, date.Location())
		isAlignedMode := m.Store.Ui.TimeTableAlignmentMode

		for id, entry := range recsBox.TimeTableEntries {
			if isAlignedMode {
				startStr := prevDateAligned.Format("15:04")
				prevDateAligned = prevDateAligned.Add(entry.TimeDiff)
				endStr := prevDateAligned.Format("15:04")
				fmt.Fprintf(&sb, "\n%s - %s - %s", paddedLines[id], startStr, endStr)
			} else {
				fmt.Fprintf(&sb, "\n%s - %dh %02dmin", paddedLines[id], entry.Hours, entry.Minutes)
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString(recsBox.WorkTimeTotal)

	toggleLabel := "align for report"
	if m.Store.Ui.TimeTableAlignmentMode {
		toggleLabel = "show total spent"
	}

	ToggleMode := zone.Mark(
		globals.ZoneToggleMode,
		style.GenericButtonStyle.Render(toggleLabel),
	)

	ButtonDayBefore := zone.Mark(
		globals.ZonePrevDate,
		style.GenericButtonStyle.Render("<< prev"),
	)

	ButtonDayAfter := zone.Mark(
		globals.ZoneNextDate,
		style.GenericButtonStyle.Render("next >>"),
	)

	return tea.NewView(zone.Mark(
		string(m.Zone),
		style.GetSectionStyle(m.IsFocused).Width(m.Width).Render(
			lipgloss.JoinVertical(
				lipgloss.Right,
				style.SectionTitle.Render(
					lipgloss.Sprintf("Timetable for %s [%s]", recsBox.DateString, m.Shortcut),
				),
				lipgloss.JoinVertical(
					lipgloss.Right,
					lipgloss.JoinHorizontal(
						lipgloss.Bottom,
						ToggleMode,
						"   ",
						ButtonDayBefore,
						"  ",
						ButtonDayAfter,
					),
					sb.String(),
				),
			),
		),
	))
}

func getPaddedTimeTableLines(entries types.TimeTableEntries) []string {
	var maxTicketLength int

	for _, entry := range entries {
		maxTicketLength = max(maxTicketLength, len(entry.Ticket))
	}

	var lines []string

	for _, entry := range entries {
		padding := maxTicketLength - len(entry.Ticket)

		var sb strings.Builder
		sb.WriteString(entry.Info)
		sb.WriteString(" - ")
		sb.WriteString(entry.Ticket)
		sb.WriteString(strings.Repeat(" ", padding))

		lines = append(lines, sb.String())
	}

	return lines
}
