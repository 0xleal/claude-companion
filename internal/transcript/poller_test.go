package transcript

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFixture(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "transcript.jsonl")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPollOnce_BasicUsage(t *testing.T) {
	fixture := `{"type":"user","message":{"content":"hello"}}
{"type":"assistant","message":{"usage":{"input_tokens":100,"output_tokens":50,"cache_read_input_tokens":200,"cache_creation_input_tokens":10}}}
{"type":"assistant","message":{"usage":{"input_tokens":150,"output_tokens":30,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}}
`
	path := writeFixture(t, fixture)

	p := NewPoller(path)
	usage, err := p.Poll()
	if err != nil {
		t.Fatal(err)
	}
	if usage.Input != 250 {
		t.Fatalf("expected input=250, got %d", usage.Input)
	}
	if usage.Output != 80 {
		t.Fatalf("expected output=80, got %d", usage.Output)
	}
	if usage.CacheRead != 200 {
		t.Fatalf("expected cache_read=200, got %d", usage.CacheRead)
	}
	if usage.CacheCreation != 10 {
		t.Fatalf("expected cache_creation=10, got %d", usage.CacheCreation)
	}
}

func TestPollOnce_IgnoresNonAssistant(t *testing.T) {
	fixture := `{"type":"user","message":{"content":"hello"}}
{"type":"progress","data":"working"}
{"type":"assistant","message":{"usage":{"input_tokens":100,"output_tokens":50}}}
`
	path := writeFixture(t, fixture)
	p := NewPoller(path)
	usage, err := p.Poll()
	if err != nil {
		t.Fatal(err)
	}
	if usage.Input != 100 {
		t.Fatalf("expected 100, got %d", usage.Input)
	}
}

func TestPoll_IncrementalReads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "transcript.jsonl")
	os.WriteFile(path, []byte(`{"type":"assistant","message":{"usage":{"input_tokens":100,"output_tokens":50}}}
`), 0644)

	p := NewPoller(path)
	usage, _ := p.Poll()
	if usage.Input != 100 {
		t.Fatalf("first poll: expected 100, got %d", usage.Input)
	}

	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	f.WriteString(`{"type":"assistant","message":{"usage":{"input_tokens":200,"output_tokens":30}}}
`)
	f.Close()

	usage, _ = p.Poll()
	if usage.Input != 300 {
		t.Fatalf("second poll: expected 300, got %d", usage.Input)
	}
}

func TestEstCost(t *testing.T) {
	usage := Usage{Input: 1000000, Output: 100000, CacheRead: 500000, CacheCreation: 50000}
	cost := usage.EstCost()
	if cost <= 0 {
		t.Fatalf("expected positive cost, got %f", cost)
	}
}

func TestStartStop(t *testing.T) {
	fixture := `{"type":"assistant","message":{"usage":{"input_tokens":100,"output_tokens":50}}}
`
	path := writeFixture(t, fixture)

	results := make(chan Usage, 10)
	p := NewPoller(path)
	stop := p.Start(100*time.Millisecond, func(u Usage) {
		results <- u
	})

	select {
	case u := <-results:
		if u.Input != 100 {
			t.Fatalf("expected 100, got %d", u.Input)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout")
	}

	stop()
}
