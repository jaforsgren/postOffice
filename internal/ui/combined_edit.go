package ui

import (
	"errors"
	"slices"

	"github.com/jaforsgren/postOffice/internal/postman"
)

const openCollectionFirst = "Open a collection first"

var errCombinedRootEdit = errors.New("the combined view's top level holds one folder per collection")

// owningCollectionName is the collection whose file holds folderPath. In the
// combined view every path starts at the group folder named after its
// collection.
func (m Model) owningCollectionName(folderPath []string) string {
	if m.isViewingMergedCollection() && len(folderPath) > 0 {
		return folderPath[0]
	}
	return m.collection.Info.Name
}

// markCollectionModified flags the collection holding folderPath as having
// unsaved changes.
func (m Model) markCollectionModified(folderPath []string) {
	m.modifiedCollections[m.owningCollectionName(folderPath)] = true
}

// saveOwningCollection writes the collection holding folderPath to its file,
// which leaves it unsaved only while request edits kept apart from it remain.
func (m Model) saveOwningCollection(folderPath []string) error {
	m.syncMergedCollection()
	name := m.owningCollectionName(folderPath)
	if err := m.saveCollectionUndoable(name); err != nil {
		return err
	}
	if !m.hasUnsavedRequestsWithPrefix(m.getRequestIdentifierByPath(name, nil, "")) {
		delete(m.modifiedCollections, name)
	}
	return nil
}

// syncMergedCollection writes combined-view edits back to the collections it
// groups (see Parser.SyncMergedCollection).
func (m Model) syncMergedCollection() {
	if m.isViewingMergedCollection() {
		m.parser.SyncMergedCollection(m.collection)
	}
}

// isCombinedRoot reports whether folderPath is the combined view's top level,
// where only the collections' group folders belong.
func (m Model) isCombinedRoot(folderPath []string) bool {
	return m.isViewingMergedCollection() && len(folderPath) == 0
}

func (m Model) blockCombinedRootEdit() Model {
	m.setError(openCollectionFirst, errCombinedRootEdit)
	return m
}

// collectionScope is the real collection holding folderPath and the path
// inside it, which in the combined view drops the leading group folder.
func (m Model) collectionScope(folderPath []string) (*postman.Collection, []string) {
	if !m.isViewingMergedCollection() || len(folderPath) == 0 {
		return m.collection, folderPath
	}
	if collection, exists := m.parser.GetCollection(folderPath[0]); exists {
		return collection, folderPath[1:]
	}
	return m.collection, folderPath
}

// requestItemID identifies a request by its own collection, so its run state,
// unsaved edits, saved responses, history and favorite are shared between
// that collection's view and the combined view.
func (m Model) requestItemID(folderPath []string, name string) string {
	if m.collection == nil {
		return ""
	}
	collection, path := m.collectionScope(folderPath)
	return m.getRequestIdentifierByPath(collection.Info.Name, path, name)
}

// variablesAt resolves the variables visible at folderPath from the collection
// holding it, so a request in the combined view never resolves another
// collection's values.
func (m Model) variablesAt(folderPath []string) []postman.VariableSource {
	collection, path := m.collectionScope(folderPath)
	return postman.GetAllVariables(collection, path, m.environment)
}

// showCollectionFolder opens the requests view at folderPath inside
// collectionName: under its group folder when the combined view shows that
// collection, otherwise in that collection's own view. found is false when
// the collection isn't loaded.
func (m Model) showCollectionFolder(collectionName string, folderPath []string) (Model, bool) {
	viewPath := slices.Clone(folderPath)
	if m.isViewingMergedCollection() && m.parser.IsCollectionActive(collectionName) {
		viewPath = append([]string{collectionName}, folderPath...)
	} else {
		collection, exists := m.parser.GetCollection(collectionName)
		if !exists {
			return m, false
		}
		m.collection = collection
		m.mergedCollectionActive = false
	}

	return m.openRequestsFolder(viewPath), true
}

// openRequestsFolder shows the current collection's requests view at
// viewPath, or at its top level when viewPath no longer exists.
func (m Model) openRequestsFolder(viewPath []string) Model {
	m.mode = ViewRequests
	m = m.loadRequestsList()
	if len(viewPath) == 0 {
		return m
	}
	if folderItems := traverseToDepth(m.collection.Items, viewPath); folderItems != nil {
		m.breadcrumb = slices.Clone(viewPath)
		m = m.applyTreeItems(folderItems, m.breadcrumb)
	}
	return m
}
