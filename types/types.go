package types

type TaskDefinition struct {
	Ticket                  string `json:"ticket"`
	Info                    string `json:"info"`
	IsFavorite              bool   `json:"isFavorite"`
	TimestampOfLastActivity int64  `json:"timestampOfLastActivity"`
}

type TaskDefinitions []TaskDefinition

type TaskDefinitionMap map[string]TaskDefinition

type TaskRecord struct {
	Ticket           string `json:"ticket"`
	Description      string `json:"description"`
	TimestampOfStart int64  `json:"timestampOfStart"`
	IsActive         bool   `json:"isActive"`
	TimestampOfEnd   int64  `json:"timestampOfEnd"`
}

type TaskRecordsByDateMap map[string]TaskRecords
type TaskRecords []TaskRecord
type TaskActiveBox struct {
	IsActive  bool
	GetRecord func() TaskRecord
	GetDef    func() TaskDefinition
}
type TaskDefBox struct {
	IsPresent bool
	IsNew     bool
	Get       func() TaskDefinition
}

type TimeMap map[Ticket]TimeMapEntry
type TimeMapEntry struct {
	Info   string
	Ticket Ticket
	Millis int
}
type TimeTable []TimeTableEntry
type TimeTableEntry struct {
	Info    string
	Ticket  Ticket
	Minutes int
}

type Settings struct {
	ThemeIndex int
}

type Ticket = string

type SectionShortcut string
type Zone string

type FocusZoneMsg string
type BlurZoneMsg string

type TaskStateChange string
