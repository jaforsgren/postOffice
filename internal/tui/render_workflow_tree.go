package tui

import (
	"fmt"
	"strings"

	"github.com/jaforsgren/postOffice/internal/workflow"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	workflowTreeExpandedMarker  = "▾ "
	workflowTreeCollapsedMarker = "▸ "
	workflowTreeLeafMarker      = "· "
	workflowTreeGuideBranch     = "├─ "
	workflowTreeGuideLastBranch = "└─ "
	workflowTreeGuideLine       = "│  "
	workflowTreeGuideBlank      = "   "
	workflowTreeTruncationTail  = "…"
	// workflowTreeHeaderRows are the heading bar and the blank line under it.
	workflowTreeHeaderRows = 2
	// workflowTreeScrollIndicatorRows are the "▲ n more" and "▼ n more" lines.
	workflowTreeScrollIndicatorRows = 2
)

var (
	// workflowTreeAccentColor backs the heading and the selected row; green
	// and red status text stays readable on it.
	workflowTreeAccentColor  = lipgloss.Color("24")
	workflowTreeHeadingStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15")).Background(workflowTreeAccentColor).Padding(0, 1)
	workflowTreeTextStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("7"))
	// workflowTreeSelectedMetaStyle keeps subtle text readable on the accent.
	workflowTreeSelectedMetaStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
)

// rowPainter renders the parts of a list row, on the accent background when
// the row is selected so the highlight runs unbroken across the line.
type rowPainter struct{ selected bool }

func (p rowPainter) paint(style lipgloss.Style, text string) string {
	if p.selected {
		style = style.Background(workflowTreeAccentColor)
	}
	return style.Render(text)
}

func (p rowPainter) text(text string) string { return p.paint(workflowTreeTextStyle, text) }

func (p rowPainter) bold(text string) string { return p.paint(workflowTreeTextStyle.Bold(true), text) }

func (p rowPainter) subtle(text string) string {
	if p.selected {
		return p.paint(workflowTreeSelectedMetaStyle, text)
	}
	return p.paint(subtleStyle, text)
}

func (p rowPainter) status(status, text string) string {
	return p.paint(workflowStatusStyle(status), text)
}

// buildWorkflowTreeLines is the heading bar and the window of tree rows
// around the cursor, each fitted to width.
func (m Model) buildWorkflowTreeLines(width, height int) []string {
	heading := workflowsListTitle + fmt.Sprintf(" (%d)", len(m.workflows)) + m.stepFilterLabel()
	lines := []string{workflowTreeHeadingStyle.Width(width).Render(ansi.Truncate(heading, width, workflowTreeTruncationTail)), ""}
	if len(m.workflows) == 0 {
		return append(lines, subtleStyle.Render(noWorkflowsMessage), subtleStyle.Render(createWorkflowHintMessage))
	}

	rows := m.workflowTreeRows()
	visible := max(height-workflowTreeHeaderRows-workflowTreeScrollIndicatorRows, 1)
	startIdx, endIdx := calculateVisibleWindow(m.workflowCursor, len(rows), visible)
	if startIdx > 0 {
		lines = append(lines, subtleStyle.Render(fmt.Sprintf("  ▲ %d more", startIdx)))
	}
	for i := startIdx; i < endIdx; i++ {
		lines = append(lines, m.workflowTreeLine(rows[i], i == m.workflowCursor, width))
	}
	if below := len(rows) - endIdx; below > 0 {
		lines = append(lines, subtleStyle.Render(fmt.Sprintf("  ▼ %d more", below)))
	}
	return lines
}

// workflowTreeLine draws one row: tree guides showing where it sits, an
// expand marker, its status in the latest run, its name and what it holds.
func (m Model) workflowTreeLine(row workflowTreeRow, selected bool, width int) string {
	paint := rowPainter{selected: selected}
	status, title, meta := m.workflowTreeRowText(row, paint)
	line := paint.subtle(workflowTreeGuides(row.guides)) +
		paint.text(m.workflowTreeMarker(row)) +
		paint.status(status, workflow.StatusIcon(status)+" ") +
		title + meta
	return paint.paint(lipgloss.NewStyle().Width(width), ansi.Truncate(line, width, workflowTreeTruncationTail))
}

func (m Model) workflowTreeRowText(row workflowTreeRow, paint rowPainter) (status, title, meta string) {
	if row.isWorkflow() {
		return m.workflowTreeWorkflowText(row, paint)
	}
	run, _ := m.latestWorkflowRun(row.workflow)
	ss := run.StepIndex[row.runID]
	meta = paint.subtle("  " + stepTargetLabel(row.step))
	if annotations := stepScriptAnnotations(row.step); annotations != "" {
		meta += paint.subtle(" " + annotations)
	}
	if row.step.IsFolder() {
		meta += m.workflowTreeFolderCount(row, paint) + tallyLabel(m.workflowTreeTally(row), paint)
	}
	if ss != nil && ss.NeverStarted() {
		return workflow.StatusPending, paint.text(row.step.ID), meta + paint.subtle(notRunLabel)
	}
	if ss != nil {
		meta += paint.subtle(stepElapsedLabel(ss))
	}
	return stepStatus(ss), paint.text(row.step.ID), meta
}

// notRunLabel marks a step its run reported skipped but never started, so it
// is not mistaken for a step a script chose to skip.
const notRunLabel = "  not run"

func (m Model) workflowTreeWorkflowText(row workflowTreeRow, paint rowPainter) (status, title, meta string) {
	wf := row.workflow
	status = m.lastRunStatus(wf)
	meta = paint.subtle("  " + stepCountLabel(len(wf.Steps)))
	if m.isViewingMergedCollection() {
		meta += paint.subtle("  [" + m.workflowOwners[wf] + "]")
	}
	if run, ok := m.latestWorkflowRun(wf); ok && status == workflow.StatusRunning {
		meta += paint.subtle(iterationLabel(run))
	}
	meta += tallyLabel(m.workflowTreeTally(row), paint)
	if wf.Description != "" {
		meta += paint.subtle("  " + wf.Description)
	}
	return status, paint.bold(wf.Name), meta
}

// workflowTreeFolderCount is how many steps a folder step's sub-workflow
// has, or why they could not be read.
func (m Model) workflowTreeFolderCount(row workflowTreeRow, paint rowPainter) string {
	if loaded := m.workflowTreeFolders[m.workflowTreeKeyOf(row)]; loaded.err != nil {
		return paint.status(workflow.StatusFailed, "  ⚠ "+loaded.err.Error())
	}
	if steps := m.workflowTreeChildSteps(row); len(steps) > 0 {
		return paint.subtle(fmt.Sprintf("  (%d)", len(steps)))
	}
	return ""
}

func (m Model) workflowTreeMarker(row workflowTreeRow) string {
	switch {
	case !row.canExpand():
		return workflowTreeLeafMarker
	case m.showsWorkflowTreeChildren(row):
		return workflowTreeExpandedMarker
	default:
		return workflowTreeCollapsedMarker
	}
}

// workflowTreeGuides draws the tree lines in front of a step: a continuing
// line for every enclosing level that has steps below, and a branch for the step.
func workflowTreeGuides(guides []bool) string {
	var b strings.Builder
	for i, last := range guides {
		switch {
		case i == len(guides)-1 && last:
			b.WriteString(workflowTreeGuideLastBranch)
		case i == len(guides)-1:
			b.WriteString(workflowTreeGuideBranch)
		case last:
			b.WriteString(workflowTreeGuideBlank)
		default:
			b.WriteString(workflowTreeGuideLine)
		}
	}
	return b.String()
}

func stepCountLabel(count int) string {
	if count == 1 {
		return "1 step"
	}
	return fmt.Sprintf("%d steps", count)
}
