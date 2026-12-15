// Lakshay Negi 241ADB131
// Resources used: <every AI tool, website and book you used; details in comments where you used them>

package main

import (
	"math"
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
	// AI (Gemini): prompt Help me implement ChunkCount(n). It should return ceil(sqrt(n)), with a minimum of 4. Explain the logic simply and handle edge cases.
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
	// AI (Gemini): prompt Help me implement SplitChunks(nums, k). Preserve order, create exactly k balanced chunks, and put larger chunks first. Explain edge cases.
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
	// AI (Gemini): prompt Help me implement MergeTwo using two indexes to merge two sorted slices. Don't modify the original slices.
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
	// AI (Gemini): prompt Help me implement MergeAll using MergeTwo. Make sure empty chunks and empty input work correctly.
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
	// AI (Gemini): prompt Help me implement SortChunks using goroutines and sync.WaitGroup. Every chunk must be sorted concurrently, and the function must wait for all goroutines.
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
	// AI (Gemini): prompt Help me implement ConcurrentSort by combining all previous functions. Make sure the original nums slice remains unchanged.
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
	// TODO
	return nil, nil
}
