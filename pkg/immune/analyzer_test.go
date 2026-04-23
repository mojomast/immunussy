package immune

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fixtureEntries returns at least 15 entries covering all scenarios.
func fixtureEntries() []Entry {
	now := time.Now()
	return []Entry{
		{Date: now.AddDate(0, 0, -10), Trigger: "public speaking", ResponseType: "adaptive", Intensity: 7, DurationMinutes: 30, CopingTool: "breathing exercise", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -9), Trigger: "email", ResponseType: "innate", Intensity: 8, DurationMinutes: 15, CopingTool: "walking", Outcome: "no_effect"},
		{Date: now.AddDate(0, 0, -8), Trigger: "deadline", ResponseType: "adaptive", Intensity: 6, DurationMinutes: 45, CopingTool: "timeboxing", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -7), Trigger: "traffic", ResponseType: "innate", Intensity: 9, DurationMinutes: 20, CopingTool: "music", Outcome: "worsened"},
		{Date: now.AddDate(0, 0, -6), Trigger: "conflict", ResponseType: "adaptive", Intensity: 8, DurationMinutes: 60, CopingTool: "journaling", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -5), Trigger: "laundry", ResponseType: "innate", Intensity: 8, DurationMinutes: 10, CopingTool: "procrastination", Outcome: "no_effect"},
		{Date: now.AddDate(0, 0, -5), Trigger: "public speaking", ResponseType: "adaptive", Intensity: 7, DurationMinutes: 25, CopingTool: "breathing exercise", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -4), Trigger: "text message", ResponseType: "innate", Intensity: 9, DurationMinutes: 5, CopingTool: "distraction", Outcome: "worsened"},
		{Date: now.AddDate(0, 0, -3), Trigger: "health issue", ResponseType: "adaptive", Intensity: 5, DurationMinutes: 40, CopingTool: "meditation", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -2), Trigger: "noise", ResponseType: "innate", Intensity: 8, DurationMinutes: 15, CopingTool: "earplugs", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -2), Trigger: "deadline", ResponseType: "adaptive", Intensity: 6, DurationMinutes: 35, CopingTool: "timeboxing", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -1), Trigger: "dishes", ResponseType: "innate", Intensity: 8, DurationMinutes: 12, CopingTool: "podcast", Outcome: "no_effect"},
		{Date: now.AddDate(0, 0, -1), Trigger: "interview", ResponseType: "adaptive", Intensity: 7, DurationMinutes: 50, CopingTool: "mock practice", Outcome: "helped"},
		{Date: now.AddDate(0, 0, 0), Trigger: "social media", ResponseType: "innate", Intensity: 9, DurationMinutes: 8, CopingTool: "app blocker", Outcome: "helped"},
		{Date: now.AddDate(0, 0, 0), Trigger: "email", ResponseType: "adaptive", Intensity: 4, DurationMinutes: 10, CopingTool: "inbox zero", Outcome: "helped"},
	}
}

func TestParseValidEntry(t *testing.T) {
	text := `date: 2024-06-15
trigger: public speaking
response_type: adaptive
intensity: 7
duration_minutes: 30
coping_tool: breathing exercise
outcome: helped`

	entry, err := parseEntry(text)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if entry.Trigger != "public speaking" {
		t.Errorf("expected trigger 'public speaking', got %q", entry.Trigger)
	}
	if entry.Intensity != 7 {
		t.Errorf("expected intensity 7, got %d", entry.Intensity)
	}
	if entry.Outcome != "helped" {
		t.Errorf("expected outcome 'helped', got %q", entry.Outcome)
	}
}

func TestParseEntryMissingDate(t *testing.T) {
	text := `trigger: public speaking
response_type: adaptive
intensity: 7
duration_minutes: 30
coping_tool: breathing exercise
outcome: helped`

	_, err := parseEntry(text)
	if err == nil {
		t.Fatal("expected error for missing date")
	}
	if !strings.Contains(err.Error(), "missing date") {
		t.Errorf("expected 'missing date' error, got: %v", err)
	}
}

func TestParseEntryInvalidIntensity(t *testing.T) {
	text := `date: 2024-06-15
trigger: public speaking
response_type: adaptive
intensity: high
duration_minutes: 30
coping_tool: breathing exercise
outcome: helped`

	_, err := parseEntry(text)
	if err == nil {
		t.Fatal("expected error for invalid intensity")
	}
}

func TestParseEntriesFromDir(t *testing.T) {
	dir := t.TempDir()
	content := `date: 2024-06-15
trigger: public speaking
response_type: adaptive
intensity: 7
duration_minutes: 30
coping_tool: breathing exercise
outcome: helped`
	if err := os.WriteFile(filepath.Join(dir, "entry1.yaml"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "entry2.yml"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	// Non-yaml file should be ignored.
	if err := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	entries, err := ParseEntries(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 2 {
		t.Errorf("expected 2 entries, got %d", len(entries))
	}
}

func TestParseEntriesEmptyDir(t *testing.T) {
	dir := t.TempDir()
	entries, err := ParseEntries(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(entries))
	}
}

func TestAntibodyBayesianUpdate(t *testing.T) {
	entries := []Entry{
		{Date: time.Now().AddDate(0, 0, -3), Trigger: "deadline", ResponseType: "adaptive", Intensity: 6, DurationMinutes: 30, CopingTool: "timeboxing", Outcome: "helped"},
		{Date: time.Now().AddDate(0, 0, -2), Trigger: "deadline", ResponseType: "adaptive", Intensity: 7, DurationMinutes: 35, CopingTool: "timeboxing", Outcome: "helped"},
		{Date: time.Now().AddDate(0, 0, -1), Trigger: "deadline", ResponseType: "adaptive", Intensity: 5, DurationMinutes: 25, CopingTool: "timeboxing", Outcome: "no_effect"},
	}

	report := Analyze(entries)
	if len(report.Antibodies) != 1 {
		t.Fatalf("expected 1 antibody, got %d", len(report.Antibodies))
	}
	ab := report.Antibodies[0]
	if ab.HelpedCount != 2 {
		t.Errorf("expected helped count 2, got %d", ab.HelpedCount)
	}
	if ab.TotalCount != 3 {
		t.Errorf("expected total count 3, got %d", ab.TotalCount)
	}
	expectedRate := 2.0 / 3.0
	if math.Abs(ab.SuccessRate-expectedRate) > 0.0001 {
		t.Errorf("expected success rate %.4f, got %.4f", expectedRate, ab.SuccessRate)
	}
}

func TestMemoryCellStrength(t *testing.T) {
	entries := []Entry{
		{Date: time.Now().AddDate(0, 0, -4), Trigger: "interview", ResponseType: "adaptive", Intensity: 7, DurationMinutes: 30, CopingTool: "mock practice", Outcome: "helped"},
		{Date: time.Now().AddDate(0, 0, -3), Trigger: "interview", ResponseType: "adaptive", Intensity: 6, DurationMinutes: 35, CopingTool: "mock practice", Outcome: "helped"},
		{Date: time.Now().AddDate(0, 0, -2), Trigger: "interview", ResponseType: "adaptive", Intensity: 8, DurationMinutes: 40, CopingTool: "mock practice", Outcome: "helped"},
		{Date: time.Now().AddDate(0, 0, -1), Trigger: "interview", ResponseType: "adaptive", Intensity: 5, DurationMinutes: 20, CopingTool: "mock practice", Outcome: "helped"},
	}

	report := Analyze(entries)
	if len(report.MemoryCells) != 1 {
		t.Fatalf("expected 1 memory cell, got %d", len(report.MemoryCells))
	}
	mc := report.MemoryCells[0]
	if mc.RepeatedExposures != 4 {
		t.Errorf("expected 4 exposures, got %d", mc.RepeatedExposures)
	}
	expectedConfidence := math.Sqrt(4)
	if math.Abs(mc.Confidence-expectedConfidence) > 0.0001 {
		t.Errorf("expected confidence %.4f, got %.4f", expectedConfidence, mc.Confidence)
	}
}

func TestStormDetectionWarning(t *testing.T) {
	now := time.Now()
	entries := []Entry{
		{Date: now.AddDate(0, 0, -6), Trigger: "deadline", ResponseType: "innate", Intensity: 8, DurationMinutes: 30, CopingTool: "panic", Outcome: "worsened"},
		{Date: now.AddDate(0, 0, -5), Trigger: "conflict", ResponseType: "innate", Intensity: 9, DurationMinutes: 40, CopingTool: "avoidance", Outcome: "worsened"},
		{Date: now.AddDate(0, 0, -4), Trigger: "health issue", ResponseType: "innate", Intensity: 8, DurationMinutes: 50, CopingTool: "worry", Outcome: "worsened"},
		{Date: now.AddDate(0, 0, -3), Trigger: "deadline", ResponseType: "innate", Intensity: 9, DurationMinutes: 35, CopingTool: "panic", Outcome: "worsened"},
		{Date: now.AddDate(0, 0, -2), Trigger: "rejection", ResponseType: "innate", Intensity: 8, DurationMinutes: 25, CopingTool: "rumination", Outcome: "worsened"},
		{Date: now.AddDate(0, 0, -1), Trigger: "financial problem", ResponseType: "innate", Intensity: 9, DurationMinutes: 45, CopingTool: "avoidance", Outcome: "worsened"},
		{Date: now.AddDate(0, 0, 0), Trigger: "deadline", ResponseType: "innate", Intensity: 8, DurationMinutes: 30, CopingTool: "panic", Outcome: "worsened"},
	}

	report := Analyze(entries)
	if !report.StormForecast.Warning {
		t.Errorf("expected storm warning, got none")
	}
	if report.StormForecast.Frequency <= 3 {
		t.Errorf("expected frequency > 3, got %d", report.StormForecast.Frequency)
	}
	if report.StormForecast.AvgIntensity <= 6.0 {
		t.Errorf("expected avg intensity > 6, got %.2f", report.StormForecast.AvgIntensity)
	}
}

func TestStormDetectionNoWarning(t *testing.T) {
	now := time.Now()
	entries := []Entry{
		{Date: now.AddDate(0, 0, -3), Trigger: "email", ResponseType: "adaptive", Intensity: 3, DurationMinutes: 10, CopingTool: "inbox zero", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -2), Trigger: "laundry", ResponseType: "adaptive", Intensity: 4, DurationMinutes: 15, CopingTool: "timer", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -1), Trigger: "cooking", ResponseType: "adaptive", Intensity: 2, DurationMinutes: 20, CopingTool: "music", Outcome: "helped"},
	}

	report := Analyze(entries)
	if report.StormForecast.Warning {
		t.Errorf("expected no storm warning, got one")
	}
}

func TestAutoimmuneDetection(t *testing.T) {
	now := time.Now()
	entries := []Entry{
		{Date: now.AddDate(0, 0, -2), Trigger: "laundry", ResponseType: "innate", Intensity: 8, DurationMinutes: 10, CopingTool: "avoidance", Outcome: "worsened"},
		{Date: now.AddDate(0, 0, -1), Trigger: "public speaking", ResponseType: "adaptive", Intensity: 8, DurationMinutes: 30, CopingTool: "breathing", Outcome: "helped"},
		{Date: now.AddDate(0, 0, 0), Trigger: "dishes", ResponseType: "innate", Intensity: 9, DurationMinutes: 12, CopingTool: "procrastination", Outcome: "no_effect"},
	}

	report := Analyze(entries)
	if len(report.AutoimmuneFlags) != 2 {
		t.Fatalf("expected 2 autoimmune flags, got %d", len(report.AutoimmuneFlags))
	}
	triggers := map[string]bool{}
	for _, f := range report.AutoimmuneFlags {
		triggers[f.Trigger] = true
	}
	if !triggers["laundry"] {
		t.Errorf("expected flag for laundry")
	}
	if !triggers["dishes"] {
		t.Errorf("expected flag for dishes")
	}
	if triggers["public speaking"] {
		t.Errorf("did not expect flag for public speaking")
	}
}

func TestAutoimmuneNoFalsePositives(t *testing.T) {
	now := time.Now()
	entries := []Entry{
		{Date: now.AddDate(0, 0, -1), Trigger: "laundry", ResponseType: "innate", Intensity: 6, DurationMinutes: 10, CopingTool: "timer", Outcome: "helped"},
		{Date: now.AddDate(0, 0, 0), Trigger: "email", ResponseType: "adaptive", Intensity: 7, DurationMinutes: 5, CopingTool: "inbox zero", Outcome: "helped"},
	}

	report := Analyze(entries)
	if len(report.AutoimmuneFlags) != 0 {
		t.Errorf("expected 0 autoimmune flags, got %d", len(report.AutoimmuneFlags))
	}
}

func TestVaccinationSchedule(t *testing.T) {
	now := time.Now()
	entries := []Entry{
		{Date: now.AddDate(0, 0, -5), Trigger: "public speaking", ResponseType: "adaptive", Intensity: 7, DurationMinutes: 30, CopingTool: "breathing exercise", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -4), Trigger: "public speaking", ResponseType: "adaptive", Intensity: 6, DurationMinutes: 25, CopingTool: "breathing exercise", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -3), Trigger: "public speaking", ResponseType: "adaptive", Intensity: 5, DurationMinutes: 20, CopingTool: "breathing exercise", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -2), Trigger: "public speaking", ResponseType: "adaptive", Intensity: 4, DurationMinutes: 15, CopingTool: "breathing exercise", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -1), Trigger: "new trigger", ResponseType: "innate", Intensity: 8, DurationMinutes: 10, CopingTool: "unknown", Outcome: "no_effect"},
	}

	report := Analyze(entries)
	for _, v := range report.VaccinationSchedule {
		if v.Trigger == "public speaking" {
			if v.IntervalDays != 30 {
				t.Errorf("expected interval 30 for public speaking (4 exposures), got %d", v.IntervalDays)
			}
		}
		if v.Trigger == "new trigger" {
			if v.IntervalDays != 3 {
				t.Errorf("expected interval 3 for new trigger (0 exposures), got %d", v.IntervalDays)
			}
		}
	}
}

func TestVaccinationScheduleSkipsStrongMemory(t *testing.T) {
	now := time.Now()
	entries := []Entry{
		{Date: now.AddDate(0, 0, -10), Trigger: "deadline", ResponseType: "adaptive", Intensity: 6, DurationMinutes: 30, CopingTool: "timeboxing", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -9), Trigger: "deadline", ResponseType: "adaptive", Intensity: 5, DurationMinutes: 25, CopingTool: "timeboxing", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -8), Trigger: "deadline", ResponseType: "adaptive", Intensity: 7, DurationMinutes: 35, CopingTool: "timeboxing", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -7), Trigger: "deadline", ResponseType: "adaptive", Intensity: 6, DurationMinutes: 30, CopingTool: "timeboxing", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -6), Trigger: "deadline", ResponseType: "adaptive", Intensity: 5, DurationMinutes: 20, CopingTool: "timeboxing", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -5), Trigger: "deadline", ResponseType: "adaptive", Intensity: 6, DurationMinutes: 25, CopingTool: "timeboxing", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -4), Trigger: "deadline", ResponseType: "adaptive", Intensity: 5, DurationMinutes: 30, CopingTool: "timeboxing", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -3), Trigger: "deadline", ResponseType: "adaptive", Intensity: 6, DurationMinutes: 35, CopingTool: "timeboxing", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -2), Trigger: "deadline", ResponseType: "adaptive", Intensity: 5, DurationMinutes: 25, CopingTool: "timeboxing", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -1), Trigger: "deadline", ResponseType: "adaptive", Intensity: 4, DurationMinutes: 20, CopingTool: "timeboxing", Outcome: "helped"},
	}

	report := Analyze(entries)
	for _, v := range report.VaccinationSchedule {
		if v.Trigger == "deadline" {
			t.Errorf("expected deadline to be skipped from vaccination schedule due to strong memory")
		}
	}
}

func TestHerdImmunityScore(t *testing.T) {
	now := time.Now()
	entries := []Entry{
		{Date: now.AddDate(0, 0, -3), Trigger: "a", ResponseType: "adaptive", Intensity: 5, DurationMinutes: 10, CopingTool: "t1", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -2), Trigger: "b", ResponseType: "adaptive", Intensity: 5, DurationMinutes: 10, CopingTool: "t2", Outcome: "helped"},
		{Date: now.AddDate(0, 0, -1), Trigger: "c", ResponseType: "innate", Intensity: 5, DurationMinutes: 10, CopingTool: "t3", Outcome: "no_effect"},
		{Date: now.AddDate(0, 0, 0), Trigger: "d", ResponseType: "innate", Intensity: 5, DurationMinutes: 10, CopingTool: "t4", Outcome: "worsened"},
	}

	report := Analyze(entries)
	expected := 50.0 // 2 adaptive / 4 total
	if math.Abs(report.HerdImmunityScore-expected) > 0.0001 {
		t.Errorf("expected herd immunity %.1f%%, got %.1f%%", expected, report.HerdImmunityScore)
	}
}

func TestAnalyzeEmptyEntries(t *testing.T) {
	report := Analyze([]Entry{})
	if report.TotalEntries != 0 {
		t.Errorf("expected 0 total entries, got %d", report.TotalEntries)
	}
}

func TestRenderMarkdownContainsSections(t *testing.T) {
	report := Analyze(fixtureEntries())
	md := RenderMarkdown(report)

	required := []string{
		"# 🛡️ Immune Report",
		"## Summary",
		"## Antibody Library",
		"## Memory Cells",
		"## Storm Forecast",
		"## Autoimmune Detection",
		"## Vaccination Schedule",
	}
	for _, section := range required {
		if !strings.Contains(md, section) {
			t.Errorf("markdown missing section: %s", section)
		}
	}
}

func TestRenderMarkdownStormWarning(t *testing.T) {
	report := Report{
		StormForecast: StormForecast{
			Warning:      true,
			Reason:       "test warning",
			AvgIntensity: 8.5,
			Frequency:    5,
		},
	}
	md := RenderMarkdown(report)
	if !strings.Contains(md, "STORM WARNING") {
		t.Errorf("expected STORM WARNING in markdown")
	}
}

func TestRenderMarkdownNoStorm(t *testing.T) {
	report := Report{
		StormForecast: StormForecast{
			Warning:      false,
			Reason:       "all clear",
			AvgIntensity: 3.0,
			Frequency:    1,
		},
	}
	md := RenderMarkdown(report)
	if !strings.Contains(md, "No storm detected") {
		t.Errorf("expected 'No storm detected' in markdown")
	}
}
