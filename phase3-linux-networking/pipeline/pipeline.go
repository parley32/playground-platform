package pipeline

import (
	"context"
	"sync"
)

func gen(ctx context.Context, nums ...int) <-chan int {
	inputs := make(chan int)
	go func() {
		for _, num := range nums {
			select {
			case <-ctx.Done():
				return
			case inputs <- num:
			}
		}
		close(inputs)
	}()
	return inputs
}

func square(ctx context.Context, inputs <-chan int) <-chan int {
	result := make(chan int)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case num, ok := <-inputs:
				if !ok {
					close(result)
					return
				}
				select {
				case <-ctx.Done():
					return
				case result <- num * num:
				}
			}
		}
	}()
	return result
}

func merge(ctx context.Context, results ...<-chan int) <-chan int {
	merge := make(chan int)
	var wg sync.WaitGroup
	for _, result := range results {
		wg.Go(func() {
			for {
				select {
				case <-ctx.Done():
					return
				case num, ok := <-result:
					if !ok {
						return
					}
					select {
					case <-ctx.Done():
						return
					case merge <- num:
					}
				}
			}
		})
	}
	go func() {
		wg.Wait()
		close(merge)
	}()
	return merge
}

func sum(ctx context.Context, input <-chan int) int {
	var sum int
	for {
		select {
		case <-ctx.Done():
			return sum
		case num, ok := <-input:
			if !ok {
				return sum
			}
			sum = sum + num
		}
	}
}
