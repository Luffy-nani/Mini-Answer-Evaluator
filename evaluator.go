package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type EvaluationResult struct {
	MarksAwarded  int    `json:"marks_awarded"`
	MaxMarks      int    `json:"max_marks"`
	Feedback      string `json:"feedback"`
	Justification string `json:"justification"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ClaudeRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	Messages  []Message `json:"messages"`
}

type ClaudeContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type ClaudeResponse struct {
	Content []ClaudeContent `json:"content"`
}

func buildPrompt(question, answer string, rubric Rubric) string {
	// Format criteria nicely for the prompt
	var criteriaList strings.Builder
	for i, c := range rubric.Criteria {
		criteriaList.WriteString(fmt.Sprintf("  %d. %s (%d mark(s))\n", i+1, c.CriteriaSentence, c.Marks))
	}

	return fmt.Sprintf(`You are a strict academic evaluator for %s.
 
Evaluate the student's answer using ONLY the rubric criteria provided below.
Do not add any extra criteria. Do not be lenient or harsh beyond what the rubric states.
 
Question:
%s
 
Student Answer:
%s
 
Rubric (Total: %d marks):
%s
Return ONLY a valid JSON object with exactly these fields:
{
  "marks_awarded": <integer, total marks the student earns based on rubric>,
  "max_marks": <integer, total maximum marks from rubric>,
  "feedback": <string, 1-2 sentences telling the student what was good and what was missing>,
  "justification": <string, explain which criteria were met and which were not>
}
 
Do not include any text outside the JSON object.`,
		rubric.Subject,
		question,
		answer,
		rubric.MaxMarks,
		criteriaList.String(),
	)
}

func Evaluate(question string, answer string, rubric Rubric, apiKey string) (EvaluationResult, error) {
	prompt := buildPrompt(question, answer, rubric)

	reqBody := ClaudeRequest{
		Model:     "claude-sonnet-4-6",
		MaxTokens: 1000,
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
	}

	convert, err := json.Marshal(reqBody)
	if err != nil {
		return EvaluationResult{}, err
	}

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(convert))
	if err != nil {
		return EvaluationResult{}, err
	}
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return EvaluationResult{}, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return EvaluationResult{}, err
	}
	var claudeResp ClaudeResponse
	if err := json.Unmarshal(respBytes, &claudeResp); err != nil {
		return EvaluationResult{}, fmt.Errorf("failed to parse Claude response: %w", err)
	}

	if len(claudeResp.Content) == 0 {
		return EvaluationResult{}, fmt.Errorf("empty response from Claude")
	}
	resultText := claudeResp.Content[0].Text
	var result EvaluationResult
	if err := json.Unmarshal([]byte(resultText), &result); err != nil {
		return EvaluationResult{}, fmt.Errorf("failed to parse evaluation result: %w", err)
	}

	return result, nil
}
