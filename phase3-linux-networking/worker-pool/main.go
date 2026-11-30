package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"
)

type WorkFunc func(ctx context.Context, j int) (int, error)

func main() {
	const prodDeadline = 2 * time.Second
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, os.Args, os.Stdout, jobWork, prodDeadline); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func jobWork(ctx context.Context, j int) (int, error) {
	timer := time.NewTimer(100 * time.Millisecond)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-timer.C:
		return j, nil
	}
}

func run(ctx context.Context, input []string, output io.Writer, work WorkFunc, deadline time.Duration) error {
	if len(input) != 3 {
		return fmt.Errorf("Usage: workerPool <workerNumber> <jobsNumber>\nExample: workerPool 3 10")
	}
	jobsNumber, err := getJobsCount(input[2])
	if err != nil {
		return err
	}
	workerNumber, err := getWorkerCount(input[1], jobsNumber)
	if err != nil {
		return err
	}

	exited := make(chan struct{})
	defer close(exited)
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		timer := time.NewTimer(deadline)
		defer timer.Stop()
		select {
		case <-timer.C:
			close(done)
		case <-exited:
		}
	})
	defer stop()

	results := make(chan int)
	jobs := make(chan int)
	var wg sync.WaitGroup
	var jobsStarted int
	var jobsFinished int

	for range workerNumber {
		wg.Go(func() {
			getReadyForWork(ctx, jobs, results, work)
		})
	}
	wg.Go(func() {
		defer close(jobs)
		for j := range jobsNumber {
			select {
			case <-ctx.Done():
				return
			case jobs <- jobsNumber - j:
				jobsStarted++
			}
		}

	})
	// closing results AFTER wg.Wait() so stuck workers don't attempt to send on a closed results channel
	go func() {
		wg.Wait()
		close(results)
	}()

printingLoop:
	for {
		select {
		case <-done:
			fmt.Fprintf(output, "Jobs Completed: %v\n", jobsFinished)
			return fmt.Errorf("shutdown: %w", context.DeadlineExceeded)
		case result, ok := <-results:
			if !ok {
				break printingLoop
			}
			jobsFinished++
			fmt.Fprintf(output, "Result: %v\n", result)
		}
	}

	fmt.Fprintf(output, "Jobs Aborted: %v, Never Started: %v, Completed: %v\n", jobsStarted-jobsFinished, jobsNumber-jobsStarted, jobsFinished)

	return nil
}

func getReadyForWork(ctx context.Context, jobs <-chan int, results chan int, work func(ctx context.Context, j int) (int, error)) {

	for {
		select {
		case <-ctx.Done():
			return
		case j, ok := <-jobs:
			if !ok {
				return
			}
			doJob(ctx, j, results, work)
		}
	}
}

// If workers need to be stopped early, abort ongoing tasks as soon as possible, without letting ongoing tasks complete (stopping task completion might be the reason for the exit).
func doJob(ctx context.Context, j int, results chan<- int, work func(ctx context.Context, j int) (int, error)) {
	result, err := work(ctx, j)
	if err != nil {
		return
	}

	select {
	case <-ctx.Done():
		return
	case results <- result:
	}
}

func getWorkerCount(input string, jobCount int) (int, error) {
	result, err := strconv.Atoi(input)
	if err != nil {
		return 0, fmt.Errorf("input %q is not a valid positive number of workers", input)
	}
	if result < 1 {
		return 0, fmt.Errorf("input %q is not a valid positive number of workers", input)
	}

	if result > jobCount {
		result = jobCount
	}
	return result, nil
}

func getJobsCount(input string) (int, error) {
	result, err := strconv.Atoi(input)
	if err != nil {
		return 0, fmt.Errorf("input %q is not a valid positive number of jobs", input)
	}
	if result < 1 {
		return 0, fmt.Errorf("input %q is not a valid positive number of jobs", input)
	}
	return result, nil
}
