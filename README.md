# Mini Answer Evaluator

A CLI tool that evaluates student answers using subject-specific rubrics and Claude (Anthropic). Built in Go for the Evalvia internship assignment.

## How to Run

Clone the repo and enter the project:
```bash
git clone https://github.com/your-username/answer-evaluator
cd answer-evaluator
```

Set your Anthropic API key:
```bash
export ANTHROPIC_API_KEY="your-key-here"
```

Run:
```bash
go run .
```

## Project Structure

```
answer-evaluator/
├── main.go        — CLI interface
├── rubrics.go     — Rubric definitions
├── retrieval.go   — Keyword matching logic
├── evaluator.go   — Claude API call and prompt
└── README.md
```

## Approach

### Rubric Design

I defined rubrics based on how answers are actually graded in each subject rather than generic criteria:

- **Physics (Class 12)** — definition, formula, units, explanation, example
- **Mathematics (Class 12)** — method chosen, steps shown, intermediate results, final answer
- **English (Class 10)** — main idea, key points, clarity, grammar
- **Computer Science** — concept, mechanism, example, trade-offs
- **Fallback** — relevance, key points, clarity, logical structure, language

Each rubric breaks marks down per criterion so the LLM evaluates criterion by criterion, not just as a whole.

### Rubric Retrieval

Given a question, the system scores each rubric based on how many of its keywords appear in the question and returns the best match. If nothing matches, the fallback rubric is used.

I thought about this in a few stages:

**Brute force — O(R × K × W)**
Three nested loops — rubrics, keywords, question words. Simple but wasteful.

**Hashmap — O(W + R×K)** — what I implemented
Build a map of question words first, then each keyword lookup becomes O(1) instead of looping through all words again. Removes the innermost loop.

**Inverted index — O(W)** — possible further optimization
Build a keyword to rubric map once at startup. Each question word maps directly to a rubric in O(1). Total cost per query is just O(W). The tradeoff is extra memory and a startup build cost. For this scale it is not necessary but would matter with thousands of rubrics.

### Prompt Design

The rubric retrieval finds the right rubric. The prompt determines how well the LLM actually uses it. A few things I was deliberate about:

Give Claude a clear role — "You are a strict academic evaluator for Physics" sets the right tone.

Inject the full rubric with marks per criterion — Claude needs to know exactly what each criterion is worth, not just the total.

Hard constraint on output — "Return ONLY a valid JSON object, no text outside it." Without this, Claude sometimes writes text before the JSON which breaks parsing.

Prevent hallucination — "Evaluate using ONLY the rubric criteria provided." Without this, Claude tends to add its own criteria.

The prompt used:

```
You are a strict academic evaluator for {Subject}.

Evaluate the student's answer using ONLY the rubric criteria provided below.
Do not add any extra criteria. Do not be lenient or harsh beyond what the rubric states.

Question:
{question}

Student Answer:
{answer}

Rubric (Total: {max_marks} marks):
  1. {criterion} ({marks} mark(s))
  2. ...

Return ONLY a valid JSON object with exactly these fields:
{
  "marks_awarded": <integer>,
  "max_marks": <integer>,
  "feedback": <1-2 sentences for the student>,
  "justification": <which criteria were met and which were not>
}

Do not include any text outside the JSON object.
```

## Improvements I Would Make

**Embeddings-based retrieval** — keyword matching breaks on paraphrasing. "Laws of motion" won't match the keyword "newton". Semantic search with embeddings would handle this properly.

**Confidence threshold for fallback** — right now any match, even a single keyword hit, returns a rubric. A minimum threshold would make the fallback trigger more reliably.

**Evaluation without rubric for comparison** — running two evaluations, one with the rubric and one without, would show how much rubrics actually improve consistency. This was the bonus task and I would add it given more time.

**Persistent rubric store** — rubrics are hardcoded right now. A real system would store them in a database and let teachers create or update them per exam.

**Multi-rubric support** — some questions span subjects. Scoring against multiple rubrics and combining the result would handle these cases better.