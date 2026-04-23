package immune

import "time"

// Entry represents a single anxiety journal entry.
type Entry struct {
	Date            time.Time `yaml:"date"`
	Trigger         string    `yaml:"trigger"`
	ResponseType    string    `yaml:"response_type"`
	Intensity       int       `yaml:"intensity"`
	DurationMinutes int       `yaml:"duration_minutes"`
	CopingTool      string    `yaml:"coping_tool"`
	Outcome         string    `yaml:"outcome"`
}

// Antibody tracks the effectiveness of a coping tool for a specific trigger.
type Antibody struct {
	Trigger     string
	CopingTool  string
	HelpedCount int
	TotalCount  int
	SuccessRate float64
}

// MemoryCell tracks confidence for handling a specific trigger.
type MemoryCell struct {
	Trigger            string
	RepeatedExposures  int
	Confidence         float64
}

// StormForecast predicts potential anxiety spikes.
type StormForecast struct {
	Warning    bool
	Reason     string
	AvgIntensity float64
	Frequency  int
}

// VaccinationRecommendation suggests gradual exposure scheduling.
type VaccinationRecommendation struct {
	Trigger         string
	RecommendedDate time.Time
	IntervalDays    int
	Reason          string
}

// AutoimmuneFlag flags disproportionate anxiety responses.
type AutoimmuneFlag struct {
	Trigger   string
	Date      time.Time
	Intensity int
	Reason    string
}

// Report is the final analysis output.
type Report struct {
	Entries               []Entry
	Antibodies            []Antibody
	MemoryCells           []MemoryCell
	StormForecast         StormForecast
	AutoimmuneFlags       []AutoimmuneFlag
	VaccinationSchedule   []VaccinationRecommendation
	HerdImmunityScore     float64
	AdaptiveCount         int
	InnateCount           int
	TotalEntries          int
}
