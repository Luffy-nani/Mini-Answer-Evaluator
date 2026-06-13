package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Mini Answer Evaluator (CLI)")
	fmt.Println()

	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		fmt.Println("Error: ANTHROPIC_API_KEY environment variable not set")
		os.Exit(1)
	}
	apiKey = strings.TrimSpace(apiKey)

	fmt.Print("Enter question: ")
	question, _ := reader.ReadString('\n')
	question = strings.TrimSpace(question)

	fmt.Print("Enter student answer: ")
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(answer)

	rubric := RetrieveRubric(question)

	fmt.Println()
	fmt.Printf("Matched Rubric: %s\n", rubric.Subject)
	fmt.Println("Criteria:")
	for i, c := range rubric.Criteria {
		fmt.Printf("  %d. %s (%d mark(s))\n", i+1, c.CriteriaSentence, c.Marks)
	}

	fmt.Println()

	fmt.Println("Evaluating...")
	fmt.Println()

	result, err := Evaluate(question, answer, rubric, apiKey)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Evaluation Result")
	fmt.Printf("Marks Awarded : %d / %d\n", result.MarksAwarded, result.MaxMarks)
	fmt.Printf("Feedback      : %s\n", result.Feedback)
	fmt.Printf("Justification : %s\n", result.Justification)
}
