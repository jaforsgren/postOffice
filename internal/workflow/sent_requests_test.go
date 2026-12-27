package workflow

import (
	"context"
	"net/http"
	"testing"

	"github.com/jaforsgren/postOffice/internal/engine"
	internalhttp "github.com/jaforsgren/postOffice/internal/http"
	"github.com/jaforsgren/postOffice/internal/postman"
)

func TestWithSentRequests_ReportsEveryRequestStepsSend(t *testing.T) {
	server := newRecordingServer(t)
	collection := &postman.Collection{
		Info:      postman.Info{Name: "Runner"},
		Variables: []postman.Variable{{Key: "base", Value: server.URL}},
		Items:     []postman.Item{{Name: "Folder", Items: []postman.Item{recordedRequest("first"), recordedRequest("second")}}},
	}
	wf, err := NewCollectionWorkflow(collection)
	if err != nil {
		t.Fatal(err)
	}

	var sent []SentRequest
	runner := NewRunner(collection, nil, engine.New(internalhttp.NewExecutor())).
		WithSentRequests(func(request SentRequest) { sent = append(sent, request) })
	runner.Run(context.Background(), wf, ExecutionOptions{}, nil)

	if len(sent) != 2 {
		t.Fatalf("sent = %d request(s), want 2", len(sent))
	}
	for i, want := range []string{"first", "second"} {
		if sent[i].ItemName != want || sent[i].RequestPath != "Folder/"+want {
			t.Errorf("sent[%d] = %q at %q, want %q at Folder/%s", i, sent[i].ItemName, sent[i].RequestPath, want, want)
		}
		if response := sent[i].Result.Response; response == nil || response.StatusCode != http.StatusOK {
			t.Errorf("sent[%d] response = %v, want 200", i, response)
		}
	}
}
