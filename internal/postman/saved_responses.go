package postman

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jaforsgren/postOffice/internal/configdir"
	"github.com/jaforsgren/postOffice/internal/logger"
)

type SavedResponse struct {
	SavedAt         time.Time           `json:"saved_at"`
	RequestMethod   string              `json:"request_method"`
	RequestURL      string              `json:"request_url"`
	RequestHeaders  map[string]string   `json:"request_headers,omitempty"`
	RequestBody     string              `json:"request_body,omitempty"`
	StatusCode      int                 `json:"status_code"`
	Status          string              `json:"status"`
	ResponseHeaders map[string][]string `json:"response_headers,omitempty"`
	Body            string              `json:"body"`
	DurationMS      int64               `json:"duration_ms"`
	// Comment explains what the saved response shows, like a variable choice's note.
	Comment string `json:"comment,omitempty"`
}

// ErrSavedResponseIndex is returned for an index past a request's saved responses.
var ErrSavedResponseIndex = errors.New("no saved response at index")

func (p *Parser) SaveResponse(itemID string, resp SavedResponse) error {
	store, err := p.loadSavedResponseStore()
	if err != nil {
		return err
	}
	store[itemID] = append(store[itemID], resp)
	return p.writeSavedResponseStore(store)
}

func (p *Parser) GetSavedResponses(itemID string) ([]SavedResponse, error) {
	store, err := p.loadSavedResponseStore()
	if err != nil {
		return nil, err
	}
	return store[itemID], nil
}

// AllSavedResponses returns every saved response keyed by request item ID.
func (p *Parser) AllSavedResponses() (map[string][]SavedResponse, error) {
	return p.loadSavedResponseStore()
}

func (p *Parser) DeleteSavedResponse(itemID string, index int) error {
	store, err := p.loadSavedResponseStore()
	if err != nil {
		return err
	}
	responses := store[itemID]
	if err := checkSavedResponseIndex(responses, index); err != nil {
		return err
	}
	store[itemID] = append(responses[:index], responses[index+1:]...)
	if len(store[itemID]) == 0 {
		delete(store, itemID)
	}
	return p.writeSavedResponseStore(store)
}

// SetSavedResponseComment replaces the comment of the request's saved response at index; an
// empty comment removes it.
func (p *Parser) SetSavedResponseComment(itemID string, index int, comment string) error {
	store, err := p.loadSavedResponseStore()
	if err != nil {
		return err
	}
	if err := checkSavedResponseIndex(store[itemID], index); err != nil {
		return err
	}
	store[itemID][index].Comment = comment
	return p.writeSavedResponseStore(store)
}

func checkSavedResponseIndex(responses []SavedResponse, index int) error {
	if index < 0 || index >= len(responses) {
		return fmt.Errorf("%w %d", ErrSavedResponseIndex, index)
	}
	return nil
}

func (p *Parser) loadSavedResponseStore() (map[string][]SavedResponse, error) {
	path, err := configdir.Path(configdir.SavedResponses)
	if err != nil {
		return nil, err
	}
	logger.Log("read %s", path)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string][]SavedResponse), nil
		}
		return nil, err
	}
	var store map[string][]SavedResponse
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, err
	}
	return store, nil
}

func (p *Parser) writeSavedResponseStore(store map[string][]SavedResponse) error {
	path, err := configdir.Path(configdir.SavedResponses)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	logger.Log("wrote %s", path)
	return configdir.WriteFile(path, data)
}
