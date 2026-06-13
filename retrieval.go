package main

import (
	"strings"
)

func RetrieveRubric(question string) Rubric {
	questionWords := make(map[string]bool)
	for _, word := range strings.Fields(strings.ToLower(question)) {
		questionWords[word] = true
	}

	maxCount := 0
	bestRubric := AllRubrics[len(AllRubrics)-1]

	for _, rubric := range AllRubrics {
		count := 0
		for _, keyword := range rubric.Keywords {
			if questionWords[keyword] {
				count++
			}
		}
		if count > maxCount {
			maxCount = count
			bestRubric = rubric
		}
	}

	return bestRubric
}
