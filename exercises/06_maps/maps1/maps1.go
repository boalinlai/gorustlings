// Implement WordCount so that it returns a map from each word in words
// to the number of times it appears in the slice.
package maps1

func WordCount(words []string) map[string]int {
	counts := make(map[string]int)
	for _, word := range words {
		counts[word]++
	}
	return counts
}
