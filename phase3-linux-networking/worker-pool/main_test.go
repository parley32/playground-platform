package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name    string
		inputs  []string
		wantErr bool
	}{
		{
			name:   "regular inputs",
			inputs: []string{"workerPool", "2", "5"},
		},
		{
			name:    "zero workers",
			inputs:  []string{"workerPool", "0", "5"},
			wantErr: true,
		},
		{
			name:    "negative jobs",
			inputs:  []string{"workerPool", "3", "-5"},
			wantErr: true,
		},
		{
			name:   "more workers than jobs",
			inputs: []string{"workerPool", "5", "3"},
		},
		{
			name:    "invalid worker number",
			inputs:  []string{"workerPool", "abab", "3"},
			wantErr: true,
		},
		{
			name:    "missing input",
			inputs:  []string{"workerPool", "2"},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := context.Context(context.Background())
			const deadline = 2 * time.Second
			if err := run(ctx, test.inputs, io.Discard, jobWork, deadline); (err != nil) != test.wantErr {
				t.Fatalf("run() returns err = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestRunResults(t *testing.T) {
	var output bytes.Buffer
	want := []string{"Result: 1", "Result: 2", "Result: 3", "Result: 4", "Result: 5"}
	ctx := context.Context(context.Background())
	const deadline = 2 * time.Second
	if err := run(ctx, []string{"workerPool", "2", "5"}, &output, jobWork, deadline); err != nil {
		t.Fatalf("run() returned an unexpected error: %v", err)
	}

	got := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(got) == 0 {
		t.Fatalf("run() failed to print the expected amount of lines")
	}
	got = got[:len(got)-1]
	sort.Strings(got)

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("run() results = %v, want %v", got, want)
	}
}

func TestGetReadyForWorkStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	jobs := make(chan int)
	results := make(chan int, 1)

	done := make(chan struct{})
	go func() {
		defer close(done)
		getReadyForWork(ctx, jobs, results, jobWork)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("worker did not exit after cancel")
	}
}

func TestCancelWorkers(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{}, 1)

	startedWork := func(ctx context.Context, j int) (int, error) {
		select {
		case started <- struct{}{}:
		default:
		}
		return jobWork(ctx, j)
	}

	go func() {
		<-started
		cancel()
	}()

	var output bytes.Buffer
	const deadline = 100 * time.Millisecond
	start := time.Now()
	if err := run(ctx, []string{"workerPool", "2", "5"}, &output, startedWork, deadline); err != nil {
		t.Fatalf("run() returned an unexpected error: %v", err)
	}

	elapsed := time.Since(start)

	if elapsed >= deadline {
		t.Fatalf("run() failed to exit quickly, wanted under: %dms, got: %dms", deadline.Milliseconds(), elapsed.Milliseconds())
	}

	got := summaryCount(t, output.String(), ",", "Never Started: ")
	if got != 3 && got != 4 {
		t.Fatalf("Never Started = %d, want 3 or 4", got)
	}

	got = summaryCount(t, output.String(), "\n", "Completed: ")
	if got != 0 {
		t.Fatalf("Completed = %d, want 0", got)
	}
}

func summaryCount(t *testing.T, out, split, label string) int {
	t.Helper()
	_, after, found := strings.Cut(out, label)
	if !found {
		t.Fatalf("run() failed to print outcome")
	}
	got, err := strconv.Atoi(strings.Split(after, split)[0])
	if err != nil {
		t.Fatalf("run() failed to print outcome with a valid number")
	}
	return got
}

func TestStuckCancelWorkers(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	defer cancel()
	started := make(chan struct{}, 1)
	release := make(chan struct{})

	t.Cleanup(func() {
		close(release)
	})

	startedWork := func(ctx context.Context, j int) (int, error) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
		return j, nil
	}

	go func() {
		<-started
		cancel()
	}()

	var output bytes.Buffer
	const deadline = 100 * time.Millisecond
	start := time.Now()
	if err := run(ctx, []string{"workerPool", "2", "5"}, &output, startedWork, deadline); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("run() returned an unexpected error: %v", err)
	}

	elapsed := time.Since(start)

	if elapsed <= deadline {
		t.Fatalf("run() exited too quickly, wanted over: %dms, got: %dms", deadline.Milliseconds(), elapsed.Milliseconds())
	}

	if elapsed >= deadline+500*time.Millisecond {
		t.Fatalf("run() exited too slowly, wanted under: %dms, got: %dms", (deadline + 500*time.Millisecond).Milliseconds(), elapsed.Milliseconds())
	}

}
