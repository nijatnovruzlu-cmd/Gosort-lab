// Nijat Novruzlu 251ADB101
// Resources used: ChatGPT (CHAT_LINK), assignment instructions, https://go.dev/tour/

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Nijat"
	StudentSurname = "Novruzlu"
	StudentID      = "251ADB101"
)

// AI (ChatGPT): prompt: full assignment "Graded lab: Concurrent Chunk Sorting"; Link: CHAT_LINK.
// AI generated the implementation of ChunkCount.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	return int(math.Ceil(math.Sqrt(float64(n))))
}

// AI (ChatGPT): same assignment prompt and link above; generated SplitChunks.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	base, extra := len(nums)/k, len(nums)%k
	start := 0
	for i := range chunks {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// AI (ChatGPT): same assignment prompt and link above; generated MergeTwo.
func MergeTwo(a, b []int) []int {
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
	return append(result, b[j:]...)
}

// AI (ChatGPT): same assignment prompt and link above; generated pairwise MergeAll.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	current := append([][]int(nil), chunks...)
	for len(current) > 1 {
		next := make([][]int, 0, (len(current)+1)/2)
		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
				next = append(next, current[i])
			}
		}
		current = next
	}
	return MergeTwo(current[0], nil)
}

// AI (ChatGPT): same assignment prompt and link above; generated SortChunks using the assignment WaitGroup example.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) { defer wg.Done(); sortFn(c) }(chunk)
	}
	wg.Wait()
}

// AI (ChatGPT): same assignment prompt and link above; generated ConcurrentSort.
func ConcurrentSort(nums []int) []int {
	copied := make([]int, len(nums))
	copy(copied, nums)
	chunks := SplitChunks(copied, ChunkCount(len(copied)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// AI (ChatGPT): same assignment prompt and link above; generated ParseNumbers using assignment parsing guidance.
func ParseNumbers(text string) ([]int, error) {
	result := make([]int, 0)
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		result = append(result, number)
	}
	return result, nil
}
