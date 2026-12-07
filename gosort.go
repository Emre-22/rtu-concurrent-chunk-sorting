// Emre Elaziz 251ADB139
// Resources used: RTU assignment and starter files, Codex with GPT-6.2 Sol.

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Emre"
	StudentSurname = "Elaziz"
	StudentID      = "251ADB139"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// AI (Codex with GPT-6.2 Sol), prompt: "finish lab"; output used: overflow-safe ceiling square root.
	if n <= 16 {
		return 4
	}
	low, high := 4, n
	for low < high {
		mid := low + (high-low)/2
		if mid <= (n-1)/mid {
			low = mid + 1
		} else {
			high = mid
		}
	}
	return low
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	// AI (Codex with GPT-6.2 Sol), prompt: "finish lab"; output used: quotient-and-remainder chunk sizes.
	chunks := make([][]int, k)
	size, extra := len(nums)/k, len(nums)%k
	start := 0
	for i := range chunks {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// AI (Codex with GPT-6.2 Sol), prompt: "finish lab"; output used: two-index merge.
	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}
	merged = append(merged, a[i:]...)
	return append(merged, b[j:]...)
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// AI (Codex with GPT-6.2 Sol), prompt: "finish lab"; output used: merge two balanced halves.
	switch len(chunks) {
	case 0:
		return nil
	case 1:
		return MergeTwo(chunks[0], nil)
	default:
		mid := len(chunks) / 2
		return MergeTwo(MergeAll(chunks[:mid]), MergeAll(chunks[mid:]))
	}
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// RTU assignment section 6: sync.WaitGroup example.
	// AI (Codex with GPT-6.2 Sol), prompt: "finish lab"; output used: one goroutine per chunk.
	var wg sync.WaitGroup
	wg.Add(len(chunks))
	for _, chunk := range chunks {
		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// RTU assignment section 6: slice aliasing and copying before sorting.
	// AI (Codex with GPT-6.2 Sol), prompt: "finish lab"; output used: copy, split, sort, then merge.
	numbers := append([]int(nil), nums...)
	chunks := SplitChunks(numbers, ChunkCount(len(numbers)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// RTU assignment section 6: strings.Split, strings.TrimSpace, strconv.Atoi, and fmt.Errorf.
	// AI (Codex with GPT-6.2 Sol), prompt: "finish lab"; output used: parser with physical line numbers.
	var numbers []int
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		numbers = append(numbers, number)
	}
	return numbers, nil
}
