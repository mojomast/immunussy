package immune

import (
	"fmt"
	"strings"
)

// RenderMarkdown renders the report as a markdown string.
func RenderMarkdown(report Report) string {
	var b strings.Builder

	b.WriteString("# 🛡️ Immune Report\n\n")
	b.WriteString("*Immunology-inspired anxiety journal analysis*\n\n")

	// Summary
	b.WriteString("## Summary\n\n")
	b.WriteString(fmt.Sprintf("- **Total Entries**: %d\n", report.TotalEntries))
	b.WriteString(fmt.Sprintf("- **Adaptive Responses**: %d\n", report.AdaptiveCount))
	b.WriteString(fmt.Sprintf("- **Innate Responses**: %d\n", report.InnateCount))
	b.WriteString(fmt.Sprintf("- **Herd Immunity Score**: %.1f%%\n\n", report.HerdImmunityScore))

	// Antibody Library
	b.WriteString("## Antibody Library\n\n")
	b.WriteString("| Trigger | Coping Tool | Success Rate | Helped / Total |\n")
	b.WriteString("|---|---|---|---|\n")
	for _, ab := range report.Antibodies {
		b.WriteString(fmt.Sprintf("| %s | %s | %.0f%% | %d / %d |\n",
			ab.Trigger, ab.CopingTool, ab.SuccessRate*100, ab.HelpedCount, ab.TotalCount))
	}
	if len(report.Antibodies) == 0 {
		b.WriteString("*No antibodies detected yet.*\n")
	}
	b.WriteString("\n")

	// Memory Cells
	b.WriteString("## Memory Cells\n\n")
	b.WriteString("| Trigger | Positive Exposures | Confidence |\n")
	b.WriteString("|---|---|---|\n")
	for _, mc := range report.MemoryCells {
		b.WriteString(fmt.Sprintf("| %s | %d | %.2f |\n", mc.Trigger, mc.RepeatedExposures, mc.Confidence))
	}
	if len(report.MemoryCells) == 0 {
		b.WriteString("*No memory cells formed yet.*\n")
	}
	b.WriteString("\n")

	// Storm Forecast
	b.WriteString("## Storm Forecast\n\n")
	if report.StormForecast.Warning {
		b.WriteString("⚠️ **STORM WARNING**\n\n")
		b.WriteString(fmt.Sprintf("- **Reason**: %s\n", report.StormForecast.Reason))
		b.WriteString(fmt.Sprintf("- **Average Intensity (last 7 entries)**: %.2f\n", report.StormForecast.AvgIntensity))
		b.WriteString(fmt.Sprintf("- **Frequency (last 7 days)**: %d entries\n\n", report.StormForecast.Frequency))
	} else {
		b.WriteString("✅ **No storm detected**\n\n")
		b.WriteString(fmt.Sprintf("- **Reason**: %s\n", report.StormForecast.Reason))
		b.WriteString(fmt.Sprintf("- **Average Intensity (last 7 entries)**: %.2f\n", report.StormForecast.AvgIntensity))
		b.WriteString(fmt.Sprintf("- **Frequency (last 7 days)**: %d entries\n\n", report.StormForecast.Frequency))
	}

	// Autoimmune Flags
	b.WriteString("## Autoimmune Detection\n\n")
	if len(report.AutoimmuneFlags) > 0 {
		b.WriteString("🚨 **Flags detected**\n\n")
		b.WriteString("| Date | Trigger | Intensity | Reason |\n")
		b.WriteString("|---|---|---|---|\n")
		for _, f := range report.AutoimmuneFlags {
			b.WriteString(fmt.Sprintf("| %s | %s | %d | %s |\n",
				f.Date.Format("2006-01-02"), f.Trigger, f.Intensity, f.Reason))
		}
		b.WriteString("\n")
	} else {
		b.WriteString("*No autoimmune responses detected.*\n\n")
	}

	// Vaccination Schedule
	b.WriteString("## Vaccination Schedule\n\n")
	if len(report.VaccinationSchedule) > 0 {
		b.WriteString("| Trigger | Recommended Date | Interval (days) | Reason |\n")
		b.WriteString("|---|---|---|---|\n")
		for _, v := range report.VaccinationSchedule {
			b.WriteString(fmt.Sprintf("| %s | %s | %d | %s |\n",
				v.Trigger, v.RecommendedDate.Format("2006-01-02"), v.IntervalDays, v.Reason))
		}
		b.WriteString("\n")
	} else {
		b.WriteString("*All triggers have strong memory cell confidence — no vaccinations needed.*\n\n")
	}

	return b.String()
}
