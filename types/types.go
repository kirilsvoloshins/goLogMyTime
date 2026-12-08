package types

import (
	"time"
)

type Ticket = string
type TaskStateChange string

type TaskDefinition struct {
	Ticket                  string `json:"ticket"`
	Info                    string `json:"info"`
	IsFavorite              bool   `json:"isFavorite"`
	TimestampOfLastActivity int64  `json:"timestampOfLastActivity"`
}

type TaskDefinitions []TaskDefinition

type TaskRecord struct {
	Ticket           string `json:"ticket"`
	Description      string `json:"description"`
	TimestampOfStart int64  `json:"timestampOfStart"`
	IsActive         bool   `json:"isActive"`
	TimestampOfEnd   int64  `json:"timestampOfEnd"`
}

type TaskInputState = string

type TaskInputBox struct {
	IsPresent     bool
	IsValidAndNew bool
	Ticket        string
	Title         string
	State         TaskInputState
}

type TaskDefBox struct {
	IsPresent bool
	IsNew     bool
	Get       func() TaskDefinition
}

type TaskActiveBox struct {
	IsActive  bool
	GetRecord func() TaskRecord
	GetDef    func() TaskDefinition
}

type TaskRecordsBox struct {
	HasRecords          bool
	TimeTableEntries    TimeTableEntries
	WorkTimeTotal       string
	DaysProgressNorm    float32
	DaysProgressPercent int
	Date                time.Time
	DateString          string
}

type TimeMap map[Ticket]TimeMapEntry
type TimeMapEntry struct {
	Info   string
	Ticket Ticket
	Millis int
}
type TimeTableEntry struct {
	Info         string
	Ticket       Ticket
	MinutesTotal int
	Hours        int
	Minutes      int
	TimeDiff     time.Duration
}
type TimeTableEntries []TimeTableEntry

type Settings struct {
	ThemeIndex int
}

type SectionShortcut string
type Zone string

type FocusZoneMsg string
type BlurZoneMsg string
