// Zeyi Feng 241ADB024
// Resources used: Concurrent Chunk Sorting lab handout and ChatGPT (Codex) for implementation guidance, initial code drafts, and revision suggestions.
package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Zeyi"
	StudentSurname = "Feng"
	StudentID      = "241ADB024"
)

func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}

	low, high := 5, n
	for low < high {
		mid := low + (high-low)/2
		// mid*mid >= n is equivalent to mid > (n-1)/mid.
		if mid > (n-1)/mid {
			high = mid
		} else {
			low = mid + 1
		}
	}
	return low
}

func SplitChunks(nums []int, k int) [][]int {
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

func MergeTwo(a, b []int) []int {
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

// AI (ChatGPT), English paraphrase of my request for this part:
// How can I use MergeTwo to efficiently merge any number of sorted chunks?
// I used the suggested approach of merging pairs in rounds.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		return MergeTwo(chunks[0], nil)
	}

	for len(chunks) > 1 {
		next := make([][]int, 0, (len(chunks)+1)/2)
		for i := 0; i+1 < len(chunks); i += 2 {
			next = append(next, MergeTwo(chunks[i], chunks[i+1]))
		}
		if len(chunks)%2 != 0 {
			next = append(next, chunks[len(chunks)-1])
		}
		chunks = next
	}
	return chunks[0]
}

// AI (ChatGPT), English paraphrase of my request for this part:
// How can I run sortFn in a separate goroutine for every chunk and wait for all of them?
// I used the sync.WaitGroup pattern from the lab handout.
func SortChunks(chunks [][]int, sortFn func([]int)) {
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

func ConcurrentSort(nums []int) []int {
	input := append([]int(nil), nums...)
	chunks := SplitChunks(input, ChunkCount(len(input)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.Trim(line, " \t\r")
		if line == "" {
			continue
		}
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, num)
	}
	return nums, nil
}
