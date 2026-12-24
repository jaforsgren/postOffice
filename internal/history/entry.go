package history

import (
	"sort"

	"github.com/jaforsgren/postOffice/internal/postman"
)

// Same reports whether other is the same recorded execution: the same request at the same time.
func (e Entry) Same(other Entry) bool {
	return e.ItemID == other.ItemID && e.Snapshot.SavedAt.Equal(other.Snapshot.SavedAt)
}

const (
	successStatusMin = 200
	successStatusMax = 299
)

// Succeeded reports whether the execution got a 2xx response without an
// error and none of its tests failed.
func (e Entry) Succeeded() bool {
	return e.Error == "" && e.Snapshot.StatusCode >= successStatusMin && e.Snapshot.StatusCode <= successStatusMax &&
		(e.Tests == nil || e.Tests.Failed == 0)
}

// ResponseSize returns the response body size in bytes.
func (e Entry) ResponseSize() int {
	return len(e.Snapshot.Body)
}

// Request rebuilds the resolved request so it can be re-sent unchanged.
// Headers are sorted by key to keep replays deterministic.
func (e Entry) Request() *postman.Request {
	keys := make([]string, 0, len(e.Snapshot.RequestHeaders))
	for key := range e.Snapshot.RequestHeaders {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	headers := make([]postman.Header, 0, len(keys))
	for _, key := range keys {
		headers = append(headers, postman.Header{Key: key, Value: e.Snapshot.RequestHeaders[key]})
	}

	req := &postman.Request{
		Method: e.Snapshot.RequestMethod,
		Header: headers,
		URL:    postman.URL{Raw: e.Snapshot.RequestURL},
	}
	if e.Snapshot.RequestBody != "" {
		req.Body = &postman.Body{Mode: postman.BodyModeRaw, Raw: e.Snapshot.RequestBody}
	}
	return req
}
