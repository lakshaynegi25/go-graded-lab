// Lakshay Negi 241ADB131
// Resources used: <every AI tool, website and book you used; details in comments where you used them>

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Lakshay"
	StudentSurname = "Negi"
	StudentID      = "241ADB131"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// AI (Gemini): Explain how to calculate ceil(sqrt(n)) with a minimum of 4. Don't write code. Give me the logic, edge cases and a few test examples.
	//   Used math.Ceil(math.Sqrt(...)) with a minimum threshold of 4.
	if n <= 16 {
		return 4
	}
	c := int(math.Ceil(math.Sqrt(float64(n))))
	if c < 4 {
		return 4
	}
	return c
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	// AI (Gemini): Explain how to divide a slice into k balanced chunks while preserving order. Give me the algorithm step by step just a summary
	//   Used quotient and remainder (len(nums)/k and len(nums)%k) so larger chunks come first.
	chunks := make([][]int, k)
	base := len(nums) / k
	rem := len(nums) % k

	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < rem {
			size++
		}
		if size == 0 {
			chunks[i] = []int{}
		} else {
			chunks[i] = nums[start : start+size]
		}
		start += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// AI (Gemini): Explain how two sorted slices can be merged using two indexes. Show me the logic with a small example, not the implementation.
	//   Two-pointer merge walking slices a and b into a newly allocated slice.
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// AI (Gemini): Explain how to merge multiple sorted chunks using MergeTwo. Give me hints about handling empty chunks.
	//   Iteratively merges each sorted chunk into an accumulator slice using MergeTwo.
	result := []int{}
	for _, chunk := range chunks {
		result = MergeTwo(result, chunk)
	}
	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// AI (Gemini): Explain how goroutines and sync.WaitGroup can sort multiple chunks concurrently. Don't provide code; explain the execution flow.
	//   Used sync.WaitGroup to spawn one goroutine per chunk and wait for all to complete.
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// AI (Gemini): Explain how to combine ChunkCount, SplitChunks, SortChunks and MergeAll into one sorting function. Give me the steps, not the solution.
	//   Copied nums into a separate backing slice before splitting/sorting so nums remains unchanged.
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	k := ChunkCount(len(numsCopy))
	chunks := SplitChunks(numsCopy, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// AI (Gemini): Explain how to read integers line by line, handle blank lines and detect invalid input with the correct line number. Give me edge cases to test.
	//   Split by newline, trim whitespace/CR, skip blanks, and parse 1-indexed lines with strconv.Atoi.
	lines := strings.Split(text, "\n")
	nums := []int{}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		val, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, trimmed)
		}
		nums = append(nums, val)
	}

	return nums, nil
}
