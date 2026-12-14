// Name: Ravan Abdullayev 251ADB100
// Resources used: ChatGPT (OpenAI), Go documentation. Conversation link: ADD_SHARED_CHAT_LINK

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Ravan"
	StudentSurname = "Abdullayev"
	StudentID      = "251ADB100"
)

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	if n <= 0 {
		return 4
	}

	count := int(math.Ceil(math.Sqrt(float64(n))))

	if count < 4 {
		count = 4
	}

	return count
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	if k < 1 {
		return nil
	}

	chunks := make([][]int, k)

	size := len(nums) / k
	extra := len(nums) % k

	start := 0

	for i := 0; i < k; i++ {
		currentSize := size

		if i < extra {
			currentSize++
		}

		chunks[i] = make([]int, currentSize)
		copy(chunks[i], nums[start:start+currentSize])

		start += currentSize
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := []int{}

	i := 0
	j := 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	for i < len(a) {
		result = append(result, a[i])
		i++
	}

	for j < len(b) {
		result = append(result, b[j])
		j++
	}

	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	for len(chunks) > 1 {
		merged := [][]int{}

		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				merged = append(merged, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				merged = append(merged, chunks[i])
			}
		}

		chunks = merged
	}

	return chunks[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for i := 0; i < len(chunks); i++ {
		wg.Add(1)

		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(chunks[i])
	}

	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	k := ChunkCount(len(nums))
	chunks := SplitChunks(nums, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	numbers := []int{}

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])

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
