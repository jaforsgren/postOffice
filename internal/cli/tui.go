package cli

import (
	"flag"
	"fmt"
	"io"

	"github.com/jaforsgren/postOffice/internal/history"
	"github.com/jaforsgren/postOffice/internal/logger"
	"github.com/jaforsgren/postOffice/internal/postman"
	"github.com/jaforsgren/postOffice/internal/tui"
	"github.com/jaforsgren/postOffice/internal/workflow"

	tea "github.com/charmbracelet/bubbletea"
)

// Main runs postOffice with the command line arguments (without the program
// name) and returns the process exit code: the TUI, or a headless command.
func Main(args []string, stdout, stderr io.Writer) int {
	if !isTUIInvocation(args) {
		return runCLI(args, stdout, stderr)
	}
	if err := runTUI(args, stderr); err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return exitRunFailed
	}
	return exitSuccess
}

func runTUI(args []string, stderr io.Writer) error {
	flags := flag.NewFlagSet(programName, flag.ContinueOnError)
	flags.SetOutput(stderr)
	logPath := flags.String("log", "", "path to log file for debugging file operations")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}

	if err := logger.Init(*logPath); err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}
	defer logger.Close()

	parser := postman.NewParser()
	if err := parser.LoadState(); err != nil {
		fmt.Fprintf(stderr, "Warning: failed to load previous state: %v\n", err)
	}

	model := tui.NewModel(parser, loadRequestHistory(stderr)).WithWorkflowRuns(loadWorkflowRuns(stderr))

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("failed to run TUI: %w", err)
	}

	return nil
}

// loadRequestHistory falls back to an in-memory history when the history file
// cannot be located or read, so the TUI still starts.
func loadRequestHistory(stderr io.Writer) *history.Store {
	historyPath, err := history.DefaultPath()
	if err != nil {
		fmt.Fprintf(stderr, "Warning: request history will not be persisted: %v\n", err)
		return history.NewStore("")
	}

	requestHistory := history.NewStore(historyPath)
	if err := requestHistory.Load(); err != nil {
		fmt.Fprintf(stderr, "Warning: failed to load request history: %v\n", err)
	}
	return requestHistory
}

// loadWorkflowRuns falls back to keeping workflow runs in memory when the run
// store cannot be located or read, so the TUI still starts.
func loadWorkflowRuns(stderr io.Writer) *workflow.RunStore {
	runsPath, err := workflow.DefaultRunStorePath()
	if err != nil {
		fmt.Fprintf(stderr, "Warning: workflow runs will not be persisted: %v\n", err)
		return workflow.NewRunStore("")
	}

	runs := workflow.NewRunStore(runsPath)
	if err := runs.Load(); err != nil {
		fmt.Fprintf(stderr, "Warning: failed to load workflow runs: %v\n", err)
	}
	return runs
}
