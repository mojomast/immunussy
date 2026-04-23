package immune

import (
	"math"
	"sort"
	"strings"
	"time"
)

// lowSeverityTriggers are triggers that typically don't warrant high anxiety.
var lowSeverityTriggers = map[string]bool{
	"morning routine": true,
	"email":           true,
	"text message":    true,
	"minor change":    true,
	"weather":         true,
	"noise":           true,
	"traffic":         true,
	"housework":       true,
	"laundry":         true,
	"dishes":          true,
	"phone call":      true,
	"social media":    true,
	"grocery shopping": true,
	"cleaning":        true,
	"cooking":         true,
}

// isLowSeverity returns true if the trigger is classified as low severity.
func isLowSeverity(trigger string) bool {
	return lowSeverityTriggers[strings.ToLower(trigger)]
}

// Analyze computes the full immunology-inspired report from journal entries.
func Analyze(entries []Entry) Report {
	if len(entries) == 0 {
		return Report{}
	}

	// Sort entries by date ascending.
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Date.Before(entries[j].Date)
	})

	report := Report{
		Entries:      entries,
		TotalEntries: len(entries),
	}

	// Count adaptive vs innate.
	for _, e := range entries {
		if e.ResponseType == "adaptive" {
			report.AdaptiveCount++
		} else {
			report.InnateCount++
		}
	}

	// Herd immunity score.
	if report.TotalEntries > 0 {
		report.HerdImmunityScore = float64(report.AdaptiveCount) / float64(report.TotalEntries) * 100.0
	}

	// Antibodies: Bayesian update per (trigger, coping_tool).
	antibodyMap := make(map[string]*Antibody)
	for _, e := range entries {
		key := e.Trigger + "::" + e.CopingTool
		ab, ok := antibodyMap[key]
		if !ok {
			ab = &Antibody{
				Trigger:    e.Trigger,
				CopingTool: e.CopingTool,
			}
			antibodyMap[key] = ab
		}
		ab.TotalCount++
		if e.Outcome == "helped" {
			ab.HelpedCount++
		}
		ab.SuccessRate = float64(ab.HelpedCount) / float64(ab.TotalCount)
	}
	for _, ab := range antibodyMap {
		report.Antibodies = append(report.Antibodies, *ab)
	}

	// Memory cells: confidence per trigger.
	memoryMap := make(map[string]*MemoryCell)
	for _, e := range entries {
		mc, ok := memoryMap[e.Trigger]
		if !ok {
			mc = &MemoryCell{Trigger: e.Trigger}
			memoryMap[e.Trigger] = mc
		}
		if e.Outcome == "helped" {
			mc.RepeatedExposures++
		}
	}
	for _, mc := range memoryMap {
		mc.Confidence = math.Sqrt(float64(mc.RepeatedExposures))
		report.MemoryCells = append(report.MemoryCells, *mc)
	}

	// Storm forecast: last 7 entries within last 7 days.
	report.StormForecast = computeStormForecast(entries)

	// Autoimmune detection.
	report.AutoimmuneFlags = detectAutoimmune(entries)

	// Vaccination schedule.
	report.VaccinationSchedule = buildVaccinationSchedule(entries, memoryMap)

	return report
}

// computeStormForecast checks if recent entries indicate a storm.
func computeStormForecast(entries []Entry) StormForecast {
	now := time.Now()
	sevenDaysAgo := now.AddDate(0, 0, -7)

	// Collect entries from last 7 days.
	recent := []Entry{}
	for _, e := range entries {
		if e.Date.After(sevenDaysAgo) || e.Date.Equal(sevenDaysAgo) {
			recent = append(recent, e)
		}
	}

	if len(recent) == 0 {
		return StormForecast{Warning: false, Reason: "No recent entries"}
	}

	// Average intensity of last 7 entries (or all recent if fewer than 7).
	sample := recent
	if len(recent) > 7 {
		sample = recent[len(recent)-7:]
	}

	var sumIntensity int
	for _, e := range sample {
		sumIntensity += e.Intensity
	}
	avg := float64(sumIntensity) / float64(len(sample))

	warning := avg > 6.0 && len(recent) > 3

	reason := "Recent activity within normal range"
	if warning {
		reason = "High average intensity and elevated frequency detected"
	}

	return StormForecast{
		Warning:      warning,
		Reason:       reason,
		AvgIntensity: avg,
		Frequency:    len(recent),
	}
}

// detectAutoimmune flags entries where intensity > 7 for low-severity triggers.
func detectAutoimmune(entries []Entry) []AutoimmuneFlag {
	flags := []AutoimmuneFlag{}
	for _, e := range entries {
		if e.Intensity > 7 && isLowSeverity(e.Trigger) {
			flags = append(flags, AutoimmuneFlag{
				Trigger:   e.Trigger,
				Date:      e.Date,
				Intensity: e.Intensity,
				Reason:    "Disproportionate anxiety for a low-severity trigger",
			})
		}
	}
	return flags
}

// buildVaccinationSchedule recommends exposure dates for triggers with low memory.
func buildVaccinationSchedule(entries []Entry, memoryMap map[string]*MemoryCell) []VaccinationRecommendation {
	// Find the last occurrence date for each trigger.
	lastOccurrence := make(map[string]time.Time)
	for _, e := range entries {
		if e.Date.After(lastOccurrence[e.Trigger]) {
			lastOccurrence[e.Trigger] = e.Date
		}
	}

	intervals := []int{3, 7, 14, 30}
	recommendations := []VaccinationRecommendation{}

	for trigger, mc := range memoryMap {
		if mc.Confidence >= 3.0 {
			continue // Strong enough memory, no vaccination needed.
		}

		idx := mc.RepeatedExposures
		if idx >= len(intervals) {
			idx = len(intervals) - 1
		}
		interval := intervals[idx]

		baseDate := lastOccurrence[trigger]
		if baseDate.IsZero() {
			baseDate = time.Now()
		}

		recommendations = append(recommendations, VaccinationRecommendation{
			Trigger:         trigger,
			RecommendedDate: baseDate.AddDate(0, 0, interval),
			IntervalDays:    interval,
			Reason:          "Memory cell strength below threshold — gradual exposure recommended",
		})
	}

	return recommendations
}
