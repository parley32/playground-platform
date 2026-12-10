package pipeline

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
)

func TestGen(t *testing.T) {
	ctx := t.Context()
	var inputs <-chan int
	want := []int{1, 2, 4, 8}
	inputs = gen(ctx, 1, 2, 4, 8)
	var got []int
	for num := range inputs {
		got = append(got, num)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("want: %d, got: %d", want, got)
	}
}

func TestSquare(t *testing.T) {
	ctx := t.Context()
	var inputs <-chan int
	inputs = gen(ctx, 1, 2, 3, 4)
	want := []int{1, 4, 9, 16}
	squared := square(ctx, inputs)
	var got []int
	for num := range squared {
		got = append(got, num)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("want: %d, got: %d", want, got)
	}

}

func TestMerge(t *testing.T) {
	ctx := t.Context()
	merged := merge(ctx, gen(ctx, 1, 2), gen(ctx, 3, 4), gen(ctx, 5))
	var got []int
	for num := range merged {
		got = append(got, num)
	}
	slices.Sort(got)
	want := []int{1, 2, 3, 4, 5}
	if !slices.Equal(got, want) {
		t.Fatalf("got: %d, want: %d", got, want)
	}
}

func TestEmptyMerge(t *testing.T) {
	ctx := t.Context()
	merged := merge(ctx)
	var got []int
	for num := range merged {
		got = append(got, num)
	}
	slices.Sort(got)
	want := []int{}
	if !slices.Equal(got, want) {
		t.Fatalf("got: %d, want: %d", got, want)
	}

}

func TestFanOutSum(t *testing.T) {
	ctx := t.Context()
	var inputs <-chan int
	slice := make([]int, 100)
	for i := range slice {
		slice[i] = i + 1
	}
	inputs = gen(ctx, slice...)
	var results [](<-chan int)
	for range 3 {
		results = append(results, square(ctx, inputs))
	}
	merged := merge(ctx, results...)
	if got := sum(ctx, merged); got != 338350 {
		t.Fatalf("want: 338350, got: %d", got)
	}
}

func TestCancelCtx(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		var inputs <-chan int
		slice := make([]int, 100)
		for i := range slice {
			slice[i] = i + 1
		}
		inputs = gen(ctx, slice...)
		var results [](<-chan int)
		for range 3 {
			results = append(results, square(ctx, inputs))
		}
		merged := merge(ctx, results...)
		<-merged
		cancel()
	})
}
