# Immune — Immunology for Anxiety and Stress Defense

Immune is a Go CLI tool and GitHub Action that analyzes anxiety journal entries using an immunology-inspired framework. It models your mental defenses as an immune system: antibodies (coping tools), memory cells (confidence), cytokine storm warnings (panic prediction), autoimmune detection (disproportionate anxiety), and vaccination schedules (gradual exposure therapy).

## Install

```bash
go install github.com/mojomast/immunussy@latest
```

Or clone and build locally:

```bash
git clone https://github.com/mojomast/immunussy.git
cd immunussy
go build -o immune .
```

## Usage

Create anxiety journal entries as YAML files in `.anxiety-log/`:

```yaml
# .anxiety-log/2024-06-15.yaml
date: 2024-06-15
trigger: public speaking
response_type: adaptive
intensity: 7
duration_minutes: 30
coping_tool: breathing exercise
outcome: helped
```

Run the analyzer:

```bash
./immune -journal-dir .anxiety-log -output IMMUNE-REPORT.md
```

### CLI Flags

| Flag | Default | Description |
|---|---|---|
| `-journal-dir` | `.anxiety-log` | Directory containing anxiety journal YAML files |
| `-output` | `IMMUNE-REPORT.md` | Output report file path |

## Test

```bash
go test ./...
```

## GitHub Action

Add Immune to your repository workflow:

```yaml
name: Immune Analysis
on: [push]
jobs:
  analyze:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: mojomast/immunussy@main
        with:
          journal-dir: '.anxiety-log'
          output-file: 'IMMUNE-REPORT.md'
      - name: Upload Report
        uses: actions/upload-artifact@v4
        with:
          name: immune-report
          path: IMMUNE-REPORT.md
```

## Journal Entry Format

Each `.yaml` or `.yml` file in the journal directory should contain:

| Field | Type | Description |
|---|---|---|
| `date` | string (YYYY-MM-DD) | Date of the entry |
| `trigger` | string | What caused the anxiety |
| `response_type` | `innate` or `adaptive` | Immediate panic vs learned coping |
| `intensity` | int (1-10) | Severity of the anxiety |
| `duration_minutes` | int | How long the episode lasted |
| `coping_tool` | string | Tool or strategy used |
| `outcome` | `helped`, `no_effect`, or `worsened` | Effectiveness of the tool |

## Report Sections

- **Antibody Library**: Success rate of each coping tool per trigger
- **Memory Cells**: Confidence built through repeated positive exposures
- **Storm Forecast**: Early warning when intensity and frequency spike
- **Autoimmune Detection**: Flags disproportionate anxiety for minor triggers
- **Vaccination Schedule**: Recommended gradual exposures using spaced repetition
- **Herd Immunity Score**: Percentage of adaptive vs innate responses

## License

MIT
