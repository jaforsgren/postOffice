package postman

import (
	"encoding/json"
	"os"

	"github.com/jaforsgren/postOffice/internal/configdir"
	"github.com/jaforsgren/postOffice/internal/logger"
	"github.com/jaforsgren/postOffice/internal/session"
)

type PersistenceConfig struct {
	CollectionPaths        []string `json:"collection_paths"`
	EnvironmentPaths       []string `json:"environment_paths"`
	ActiveCollectionNames  []string `json:"active_collection_names,omitempty"`
	ActiveEnvironmentNames []string `json:"active_environment_names,omitempty"`
}

// mergeUniqueStrings unions a and b, preserving a's order first, then any of
// b's entries not already present in a.
func mergeUniqueStrings(a, b []string) []string {
	seen := make(map[string]bool, len(a)+len(b))
	result := make([]string, 0, len(a)+len(b))

	for _, v := range a {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	for _, v := range b {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}

	return result
}

// Session is the TUI's session: the shared view, selections and top bar state, and the
// collection, environment and folder it had open.
type Session struct {
	session.Common
	CollectionName  string `json:"collection_name"`
	EnvironmentName string `json:"environment_name"`
	// CombinedView reopens the combined view of the active collections
	// instead of CollectionName.
	CombinedView bool     `json:"combined_view,omitempty"`
	Breadcrumb   []string `json:"breadcrumb"`
	// LegacyMode and LegacyCursor are the view number and cursor row older
	// versions saved instead of View and Selections. The TUI reads them once
	// when View is empty; the next save drops them.
	LegacyMode   *int `json:"mode,omitempty"`
	LegacyCursor *int `json:"cursor,omitempty"`
	// Watches are the PEEK requests the TUI was watching, resumed on startup.
	Watches []WatchedRequest `json:"watches,omitempty"`
	// CLI is the headless commands' own selection, kept apart from the TUI's
	// so neither overwrites the other.
	CLI *CLISelection `json:"cli,omitempty"`
}

// WatchedRequest names a watched PEEK request by its collection, its folder
// path within that collection and its name.
type WatchedRequest struct {
	Collection string   `json:"collection"`
	FolderPath []string `json:"folder_path,omitempty"`
	Request    string   `json:"request"`
}

// CLISelection is the collection, environment and workflow headless commands
// use when none is given, as file paths.
type CLISelection struct {
	CollectionPath  string `json:"collection_path,omitempty"`
	EnvironmentPath string `json:"environment_path,omitempty"`
	WorkflowPath    string `json:"workflow_path,omitempty"`
}

// StateFilePath is the file listing the loaded collections and environments, postOffice's main
// config.
func StateFilePath() (string, error) {
	return configdir.Path(configdir.Collections)
}

func (p *Parser) SaveState() error {
	configPath, err := StateFilePath()
	if err != nil {
		logger.LogError("SaveState", configdir.Collections, err)
		return err
	}

	// Read whatever is currently on disk so a second, concurrently running
	// session doesn't clobber collections/environments a different session
	// loaded — paths only ever grow (there's no unload), so it's always safe
	// to union them rather than overwrite. Missing/corrupt file is fine; it
	// just means there's nothing to merge with yet.
	var onDisk PersistenceConfig
	if data, err := os.ReadFile(configPath); err == nil {
		_ = json.Unmarshal(data, &onDisk)
	}

	collectionPaths := make([]string, 0)
	for name := range p.collections {
		if path, exists := p.pathMap[name]; exists {
			collectionPaths = append(collectionPaths, path)
		}
	}

	environmentPaths := make([]string, 0)
	for name := range p.environments {
		if path, exists := p.envPathMap[name]; exists {
			environmentPaths = append(environmentPaths, path)
		}
	}

	config := PersistenceConfig{
		CollectionPaths:        mergeUniqueStrings(onDisk.CollectionPaths, collectionPaths),
		EnvironmentPaths:       mergeUniqueStrings(onDisk.EnvironmentPaths, environmentPaths),
		ActiveCollectionNames:  p.ActiveCollections(),
		ActiveEnvironmentNames: p.ActiveEnvironments(),
	}

	return saveToFile(config, configPath, "SaveState")
}

// LoadState loads the collections and environments the state file lists and makes the listed
// ones active, replacing the active sets; already loaded ones stay loaded.
func (p *Parser) LoadState() error {
	configPath, err := StateFilePath()
	if err != nil {
		logger.LogError("LoadState", configdir.Collections, err)
		return err
	}

	logger.Log("read %s", configPath)
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		logger.LogError("LoadState", configPath, err)
		return err
	}

	var config PersistenceConfig
	if err := json.Unmarshal(data, &config); err != nil {
		logger.LogError("LoadState", configPath, err)
		return err
	}

	for _, path := range config.CollectionPaths {
		_, _ = p.LoadCollection(path)
	}

	for _, path := range config.EnvironmentPaths {
		_, _ = p.LoadEnvironment(path)
	}

	p.activeCollections = nil
	for _, name := range config.ActiveCollectionNames {
		if _, exists := p.collections[name]; exists {
			p.activeCollections = append(p.activeCollections, name)
		}
	}

	p.activeEnvironments = nil
	for _, name := range config.ActiveEnvironmentNames {
		if _, exists := p.environments[name]; exists {
			p.activeEnvironments = append(p.activeEnvironments, name)
		}
	}

	return nil
}

// SaveSession saves the TUI's session, keeping the stored CLI selection.
func (p *Parser) SaveSession(tui Session) error {
	tui.CLI = nil
	if stored, err := p.LoadSession(); err == nil {
		tui.CLI = stored.CLI
	}
	return saveSessionFile(tui, "SaveSession")
}

// LoadCLISelection returns the stored CLI selection, empty when none is
// stored or the session file can't be read.
func (p *Parser) LoadCLISelection() *CLISelection {
	stored, err := p.LoadSession()
	if err != nil || stored.CLI == nil {
		return &CLISelection{}
	}
	return stored.CLI
}

// SaveCLISelection saves the CLI selection, keeping the stored TUI session.
func (p *Parser) SaveCLISelection(selection *CLISelection) error {
	stored, err := p.LoadSession()
	if err != nil {
		stored = Session{}
	}
	stored.CLI = selection
	return saveSessionFile(stored, "SaveCLISelection")
}

func saveSessionFile(toSave Session, logLabel string) error {
	sessionPath, err := configdir.Path(configdir.Session)
	if err != nil {
		logger.LogError(logLabel, configdir.Session, err)
		return err
	}
	if err := configdir.EnsureDir(); err != nil {
		logger.LogError(logLabel, sessionPath, err)
		return err
	}
	logger.Log("wrote %s", sessionPath)
	if err := session.Save(sessionPath, toSave); err != nil {
		logger.LogError(logLabel, sessionPath, err)
		return err
	}
	return nil
}

// LoadSession reads the session file; without one it is the zero Session.
func (p *Parser) LoadSession() (Session, error) {
	sessionPath, err := configdir.Path(configdir.Session)
	if err != nil {
		logger.LogError("LoadSession", configdir.Session, err)
		return Session{}, err
	}

	logger.Log("read %s", sessionPath)
	loaded, err := session.Load[Session](sessionPath)
	if err != nil {
		logger.LogError("LoadSession", sessionPath, err)
		return Session{}, err
	}
	return loaded, nil
}

// FavoritesConfig persists the set of favorited requests, identified by the
// same "collection/folder/.../name" IDs used elsewhere in the TUI.
type FavoritesConfig struct {
	ItemIDs []string `json:"item_ids"`
}

// SaveFavorites writes the full set of favorited item IDs to disk, overwriting
// whatever was there before — the TUI always calls this with its complete
// in-memory set, so there's nothing to merge.
func SaveFavorites(itemIDs []string) error {
	favoritesPath, err := configdir.Path(configdir.Favorites)
	if err != nil {
		logger.LogError("SaveFavorites", configdir.Favorites, err)
		return err
	}
	return saveToFile(FavoritesConfig{ItemIDs: itemIDs}, favoritesPath, "SaveFavorites")
}

// LoadFavorites reads the favorited item IDs from disk. A missing file is not
// an error — it just means nothing has been favorited yet.
func LoadFavorites() ([]string, error) {
	favoritesPath, err := configdir.Path(configdir.Favorites)
	if err != nil {
		logger.LogError("LoadFavorites", configdir.Favorites, err)
		return nil, err
	}

	logger.Log("read %s", favoritesPath)
	data, err := os.ReadFile(favoritesPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		logger.LogError("LoadFavorites", favoritesPath, err)
		return nil, err
	}

	var config FavoritesConfig
	if err := json.Unmarshal(data, &config); err != nil {
		logger.LogError("LoadFavorites", favoritesPath, err)
		return nil, err
	}

	return config.ItemIDs, nil
}
