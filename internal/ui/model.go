package ui

import (
	"context"
	"time"

	"github.com/jaforsgren/postOffice/internal/engine"
	"github.com/jaforsgren/postOffice/internal/grpc"
	"github.com/jaforsgren/postOffice/internal/history"
	"github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/postman"
	"github.com/jaforsgren/postOffice/internal/script"
	"github.com/jaforsgren/postOffice/internal/suggest"
	"github.com/jaforsgren/postOffice/internal/ui/kit"
	"github.com/jaforsgren/postOffice/internal/workflow"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

type ViewState int

const (
	ViewCollections ViewState = iota
	ViewRequests
	ViewResponse
	ViewInfo
	ViewEnvironments
	ViewVariables
	ViewEdit
	ViewChanges
	ViewJSON
	ViewLog
	ViewFileBrowser
	ViewGRPCReflect
	ViewWorkflows
	ViewWorkflowRun
	ViewSavedResponses
	ViewHelp
	ViewRequestVariables
	ViewHistory
	ViewHistoryDiff
	ViewTiming
	ViewDependencyGraph
	ViewListeners
	ViewListenerMessage
)

type GRPCReflectPhase int

const (
	GRPCPhaseServices GRPCReflectPhase = iota
	GRPCPhaseMethods
)

const viewUnset ViewState = -1

// workflowProgressBuffer is how many run state snapshots may queue before the
// runner blocks waiting for the TUI to render them.
const workflowProgressBuffer = 20

type EditType int

const (
	EditTypeNone EditType = iota
	EditTypeRequest
	EditTypeEnvVariable
	EditTypeCollectionVariable
	EditTypeFolderVariable
	EditTypeGRPCRequest
)

type RequestExecution struct {
	Status     string
	Timestamp  time.Time
	Duration   time.Duration
	Response   *http.Response
	TestResult *script.TestResult
	Inputs     requestInputs
}

type requestFinishedMsg struct {
	ItemID          string
	Response        *http.Response
	TestResult      *script.TestResult
	Collection      *postman.Collection
	Environment     *postman.Environment
	EnvironmentName string
	// CollectionName is the collection the request belongs to; replays keep the original's.
	CollectionName string
	Protocol       history.Protocol
	ItemName       string
	IsModified     bool
	Replayed       bool
	// Cancelled is set when the request was cancelled before it completed.
	Cancelled bool
}

type Model struct {
	parser *postman.Parser
	engine *engine.Engine
	// runEngine sends workflow and folder run steps. Its bash scripts get no
	// terminal: taking it over would hide the run's progress and swallow its
	// keys (ctrl+x, X) for every step, so their prompts read EOF instead.
	runEngine         *engine.Engine
	terminal          *shellTerminal
	commandRegistry   *CommandRegistry
	mode              ViewState
	commandMode       bool
	commandInput      textinput.Model
	commandHistory    []string
	historyIndex      int
	commandSuggestion string
	cursor            int
	items             []string
	currentItems      []postman.Item
	currentItemPaths  [][]string
	expandedFolders   map[string]bool
	collection        *postman.Collection
	breadcrumb        []string
	width             int
	height            int
	statusMessage     string
	statusIsError     bool
	// statusGeneration counts status messages, so a clear scheduled for an older one is ignored.
	statusGeneration int
	lastResponse     *http.Response
	lastTestResult   *script.TestResult
	currentInfoItem  *postman.Item
	jsonContent      string
	searchMode       bool
	searchInput      textinput.Model
	searchActive     bool
	filteredItems    []string
	filteredIndices  []int
	allItems         []string
	allCurrentItems  []postman.Item
	// allVariables holds the Variables list while a search filters it.
	allVariables []postman.VariableSource
	// workflowTreeQuery is the workflows tree search, lower case (see searchWorkflowTree).
	workflowTreeQuery string
	environment       *postman.Environment
	// mergedCollectionActive/mergedEnvironmentActive mark m.collection/m.environment
	// as the synthetic, read-only result of Parser.MergedCollection/MergedEnvironment
	// rather than a real loaded one — used to block edits against it.
	mergedCollectionActive  bool
	mergedEnvironmentActive bool
	previousMode            ViewState
	variables               []postman.VariableSource
	envVarCursor            int

	editType             EditType
	editRequest          *postman.Request
	editRequestSnapshot  *postman.Request
	editItemName         string
	editOriginalName     string
	editFieldCursor      int
	editFieldInput       textinput.Model
	editFieldTextArea    textarea.Model
	editFieldMode        bool
	modifiedItems        map[string]bool
	modifiedCollections  map[string]bool
	modifiedEnvironments map[string]bool
	modifiedRequests     map[string]*postman.Request
	editItemPath         []string

	pathParams        map[string]string
	requestPathParams map[string]map[string]string

	fieldCompletion fieldCompletion
	fieldValueIndex *suggest.Index

	editIsNewItem bool
	// pendingPrefix is the first key of a two-key sequence (keyYank, keyTop), or empty.
	pendingPrefix string
	// responsePanelItem is the request the Response view was opened on with
	// i, whose definition it shows above the exchange; nil otherwise.
	responsePanelItem *postman.Item

	requestVarsItem        postman.Item
	requestVarsFolderPath  []string
	requestVarsCursor      int
	requestVarEdit         requestVarEditState
	requestVarChoiceCursor int
	requestVarsReturnMode  ViewState
	// requestVarsScope makes the panel list the variables defined on the
	// collection or folder at requestVarsFolderPath, instead of the ones
	// requestVarsItem uses.
	requestVarsScope         bool
	requestTypeSelectionMode bool

	responseViewport viewport.Model
	infoViewport     viewport.Model
	jsonViewport     viewport.Model
	logView          *kit.LogView

	fileBrowserActive  bool
	fileBrowserCwd     string
	fileBrowserPath    []string
	fileBrowserCommand string

	requestExecutions  map[string]*RequestExecution
	lastExecutedItemID string
	// inFlightRequests cancels each request still being sent, by item ID.
	inFlightRequests map[string]context.CancelFunc

	splitViewActive bool
	topBarHidden    bool
	// savedSession is the session as last written, so only a changed one is saved again.
	savedSession postman.Session
	// sessionSavedAt is when the session was last written, which throttles saving it.
	sessionSavedAt time.Time
	// splitFocus is the split view pane j/k scroll instead of the list.
	splitFocus      splitPane
	splitPaneScroll [splitPaneCount]int

	grpcEditEndpoint    string
	grpcEditMethod      string
	grpcEditTLS         bool
	grpcReflectServices []grpc.ServiceInfo
	grpcSelectedService int
	grpcReflectPhase    GRPCReflectPhase

	workflows []*workflow.Workflow
	// workflowOwners is the collection each listed workflow belongs to (see listWorkflows).
	workflowOwners map[*workflow.Workflow]string
	// workflowCursor indexes workflowTreeRows: workflows and the steps of expanded ones.
	workflowCursor int
	// workflowTreeExpanded are the expanded rows of the workflows tree;
	// workflowTreeFolders caches the sub-workflow steps of its folder steps.
	workflowTreeExpanded map[workflowTreeKey]bool
	workflowTreeFolders  map[workflowTreeKey]folderStepsLoad
	// workflowStepFilter hides steps by their latest run's status.
	workflowStepFilter stepStatusFilter
	// activeWorkflow is the workflow the last step action or run was on (see withSelectedWorkflow).
	activeWorkflow *workflow.Workflow
	// activeWorkflowCollection is the collection activeWorkflow belongs to (see activateWorkflow).
	activeWorkflowCollection string
	workflowState            workflow.ExecutionState
	// partialRunBase is the previous run a partial run in progress merges into; nil otherwise.
	partialRunBase *workflow.ExecutionState
	workflowChan   <-chan workflowProgressMsg
	// workflowRunKey names the run in progress (or last started) in workflowRuns;
	// workflowRunGeneration numbers runs, so ticks of an earlier run are dropped.
	workflowRunKey        workflow.RunKey
	workflowRunGeneration int
	// workflowRuns keeps each workflow's latest finished run (see WithWorkflowRuns).
	workflowRuns *workflow.RunStore
	// cancelWorkflowRun stops the workflow run in progress; nil when none is.
	cancelWorkflowRun context.CancelFunc
	// abortWorkflowStep aborts one running step of the run in progress (Runner.Abort); nil when none is.
	abortWorkflowStep func(runID string) bool
	workflowViewport  viewport.Model
	// workflowPreviewOpen shows beside the workflows tree the selected step's
	// logs, request and response, or on a workflow's row its steps and last
	// run; workflowPreviewScroll scrolls it.
	workflowPreviewOpen   bool
	workflowPreviewScroll int
	addingWorkflowStep    bool

	// pendingConfirmation holds an action awaiting a y/n answer (folder runs, deletions);
	// while set, the next key press answers the prompt instead of reaching normal mode.
	pendingConfirmation *pendingConfirmation
	// runSettings are the :runopts options applied to every workflow/folder run.
	runSettings runSettings
	// savedWorkflowIDs maps each collection shown by savedWorkflowIDsCollection (one, or
	// every active one in the combined view) to its workflow IDs on disk, cached so the
	// requests list can mark folders that have a saved workflow.
	savedWorkflowIDs           map[string]map[string]bool
	savedWorkflowIDsCollection string
	// combinedWorkflowCollection is the collection whose workflows the workflow views use
	// in the combined view (see workflowCollectionName).
	combinedWorkflowCollection string

	savedResponses       []postman.SavedResponse
	savedResponseCursor  int
	savedResponseItemID  string
	viewingSavedResponse bool
	// requestRecordsOpen stacks the saved responses under the history (see request_records.go).
	requestRecordsOpen bool

	helpViewport   viewport.Model
	helpShowAll    bool
	helpReturnMode ViewState

	// undoHistory undoes and redoes the collection and environment edits saved from the TUI.
	undoHistory *undoHistory

	requestHistory       *history.Store
	requestHistoryCursor int
	requestHistoryScope  requestHistoryScope
	historyReturnMode    ViewState
	historyDiffViewport  viewport.Model
	// historySplitActive shows the selected entry's details beside the history;
	// historyDetailScroll scrolls them.
	historySplitActive  bool
	historyDetailScroll int
	// historyFilter hides entries by outcome, protocol or environment;
	// historyQuery is the history's search, in lower case.
	historyFilter historyFilter
	historyQuery  string
	// historyMark is the entry = diffs the selected one against; nil when none is marked.
	historyMark *history.Entry
	historyDiff historyDiffState
	// historyGrouped lists one row per request; historyExpandedGroups are the
	// item IDs of the groups that list their entries too.
	historyGrouped        bool
	historyExpandedGroups map[string]bool
	// listeners are the background watches of PEEK requests, by item ID.
	listeners map[string]*listener
	// listenedMessages are every listener's messages, oldest first.
	listenedMessages []listenedMessage
	listenerCursor   int
	// listenedMessagesAbove counts the messages that arrived above the
	// selection while it was held in place.
	listenedMessagesAbove   int
	listenerMessageViewport viewport.Model
	// listenersReturnMode is where the listeners view was opened from.
	listenersReturnMode ViewState
	// listenerFilter is the item ID of the listener whose messages alone are
	// listed; empty lists every listener's.
	listenerFilter string
	// listenerQuery is the listeners view's search, in lower case.
	listenerQuery string
	// listenersPaused holds new messages in heldListenedMessages instead of
	// listing them.
	listenersPaused      bool
	heldListenedMessages []listenedMessage
	// unseenListenedMessages counts the messages that arrived while the
	// listeners view was closed.
	unseenListenedMessages int

	// lastRepeatableKey is the key of the last repeatable action, which "." repeats.
	lastRepeatableKey string

	// jumps is the jumplist of requests view locations, oldest first, with
	// jumpIndex the position ctrl+o/ctrl+] move from (len(jumps) when not
	// jumping). lastJumpLocation is where the requests view last was, and
	// jumping marks a move made by the jumplist itself, which isn't recorded.
	jumps            []jumpLocation
	jumpIndex        int
	lastJumpLocation jumpLocation
	jumping          bool

	// favorites maps a request's "collection/folder/.../name" identifier
	// (see requestItemID) to true when it's been favorited.
	favorites             map[string]bool
	viewingFavorites      bool
	favoritesReturnCursor int

	prerequisiteRun *prerequisiteRun
	dependencyGraph dependencyGraphView

	// requestRepeat is the request repeat run in progress (repeatRunKey, :repeat);
	// requestRepeatResult the last one to finish, shown with its last response.
	requestRepeat       *requestRepeatRun
	requestRepeatResult *requestRepeatResult
}

// grpcReflectFinishedMsg carries the result of an async gRPC server reflection call.
type grpcReflectFinishedMsg struct {
	Services []grpc.ServiceInfo
	Err      error
}

// workflowProgressMsg carries a workflow state snapshot from the async runner.
// Done is true when the workflow has finished.
type workflowProgressMsg struct {
	State workflow.ExecutionState
	Done  bool
	// Sent, when set, reports a request a step sent instead of a state snapshot; State is empty.
	Sent *workflow.SentRequest
}

// workflowRun runs a workflow with runner until it finishes or ctx is cancelled.
type workflowRun func(ctx context.Context, runner *workflow.Runner, onChange func(workflow.ExecutionState)) workflow.ExecutionState

// waitForWorkflow returns a tea.Cmd that blocks until the run's next message arrives on ch.
func waitForWorkflow(ch <-chan workflowProgressMsg) tea.Cmd {
	return func() tea.Msg { return <-ch }
}

func NewModel(parser *postman.Parser, requestHistory *history.Store) Model {
	cmdInput := textinput.New()
	cmdInput.Placeholder = "Enter command..."
	cmdInput.CharLimit = 500

	searchInput := textinput.New()
	searchInput.Placeholder = "Search..."
	searchInput.CharLimit = 100

	editFieldInput := textinput.New()
	editFieldInput.CharLimit = 1000

	editFieldTextArea := textarea.New()
	editFieldTextArea.CharLimit = 50000

	terminal := newShellTerminal()
	httpExecutor := http.NewExecutor()

	m := Model{
		parser:                  parser,
		engine:                  engine.NewWithTerminal(httpExecutor, terminal),
		runEngine:               engine.New(httpExecutor),
		terminal:                terminal,
		commandRegistry:         NewCommandRegistry(),
		mode:                    ViewCollections,
		commandMode:             false,
		commandInput:            cmdInput,
		commandHistory:          []string{},
		historyIndex:            -1,
		commandSuggestion:       "",
		cursor:                  0,
		items:                   []string{},
		currentItems:            []postman.Item{},
		expandedFolders:         make(map[string]bool),
		workflowTreeExpanded:    make(map[workflowTreeKey]bool),
		workflowTreeFolders:     make(map[workflowTreeKey]folderStepsLoad),
		breadcrumb:              []string{},
		previousMode:            viewUnset,
		searchInput:             searchInput,
		editFieldInput:          editFieldInput,
		editFieldTextArea:       editFieldTextArea,
		modifiedItems:           make(map[string]bool),
		modifiedCollections:     make(map[string]bool),
		modifiedEnvironments:    make(map[string]bool),
		modifiedRequests:        make(map[string]*postman.Request),
		pathParams:              make(map[string]string),
		requestPathParams:       make(map[string]map[string]string),
		responseViewport:        viewport.New(0, 0),
		infoViewport:            viewport.New(0, 0),
		jsonViewport:            viewport.New(0, 0),
		logView:                 newLogView(),
		workflowViewport:        viewport.New(0, 0),
		helpViewport:            viewport.New(0, 0),
		requestHistory:          requestHistory,
		undoHistory:             newUndoHistory(),
		historyReturnMode:       viewUnset,
		historyDiffViewport:     viewport.New(0, 0),
		historyExpandedGroups:   make(map[string]bool),
		listeners:               make(map[string]*listener),
		listenerMessageViewport: viewport.New(0, 0),
		listenersReturnMode:     viewUnset,
		requestExecutions:       make(map[string]*RequestExecution),
		inFlightRequests:        make(map[string]context.CancelFunc),
		favorites:               make(map[string]bool),
		workflowRuns:            workflow.NewRunStore(""),
	}
	if ids, err := postman.LoadFavorites(); err == nil {
		for _, id := range ids {
			m.favorites[id] = true
		}
	}
	// Init waits for the listeners the session resumes.
	m, _ = m.restoreSession()
	m.savedSession = m.captureSession()
	return m
}

// Init waits for the listeners resumed from the previous session.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.waitForAllListeners(), m.terminal.waitForHandOff())
}
