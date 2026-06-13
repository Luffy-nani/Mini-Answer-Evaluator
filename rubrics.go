package main

type Criterion struct {
	CriteriaSentence string
	Marks            int
}

type Rubric struct {
	Id       string
	Keywords []string
	Subject  string
	MaxMarks int
	Criteria []Criterion
}

// For evaluation
var AllRubrics = []Rubric{
	{
		Id:       "physics_12",
		Subject:  "Physics (Class 12)",
		Keywords: []string{"force", "velocity", "acceleration", "momentum", "energy", "newton", "gravity", "mass", "motion", "work", "power", "wave", "current", "voltage", "resistance", "charge", "electric", "magnetic", "lens", "refraction", "reflection", "pressure", "density"},
		MaxMarks: 5,
		Criteria: []Criterion{
			{CriteriaSentence: "Correct definition or concept is stated", Marks: 1},
			{CriteriaSentence: "Relevant formula is mentioned (e.g. F=ma, E=mc²)", Marks: 1},
			{CriteriaSentence: "Correct units are mentioned where applicable", Marks: 1},
			{CriteriaSentence: "Logical explanation or derivation is provided", Marks: 1},
			{CriteriaSentence: "A relevant example or real-world application is given", Marks: 1},
		},
	},
	{
		Id:       "math_12",
		Subject:  "Mathematics (Class 12)",
		Keywords: []string{"integral", "derivative", "differentiate", "matrix", "determinant", "limit", "function", "equation", "theorem", "proof", "vector", "probability", "permutation", "combination", "trigonometry", "sin", "cos", "tan", "log", "polynomial", "sequence", "series"},
		MaxMarks: 5,
		Criteria: []Criterion{
			{CriteriaSentence: "Correct method or approach is chosen", Marks: 1},
			{CriteriaSentence: "All steps are shown clearly and in order", Marks: 2},
			{CriteriaSentence: "Intermediate results are correct", Marks: 1},
			{CriteriaSentence: "Final answer is correct with proper notation", Marks: 1},
		},
	},
	{
		Id:       "english_10",
		Subject:  "English (Class 10)",
		Keywords: []string{"poem", "prose", "author", "character", "theme", "metaphor", "simile", "figure of speech", "paragraph", "essay", "comprehension", "grammar", "tense", "voice", "narration", "story", "plot", "moral", "passage", "stanza", "rhyme", "tone"},
		MaxMarks: 5,
		Criteria: []Criterion{
			{CriteriaSentence: "Main idea or interpretation is correctly explained", Marks: 1},
			{CriteriaSentence: "Key points from the text are covered", Marks: 2},
			{CriteriaSentence: "Explanation is clear and coherent", Marks: 1},
			{CriteriaSentence: "Proper grammar and language is used", Marks: 1},
		},
	},
	{
		Id:       "cs_general",
		Subject:  "Computer Science",
		Keywords: []string{"algorithm", "array", "loop", "function", "class", "object", "database", "network", "operating system", "memory", "stack", "queue", "tree", "graph", "sorting", "searching", "complexity", "recursion", "pointer", "compiler", "process", "thread", "cpu", "binary", "protocol", "http", "tcp", "ip", "cache", "deadlock"},
		MaxMarks: 5,
		Criteria: []Criterion{
			{CriteriaSentence: "Correct definition or concept is explained", Marks: 1},
			{CriteriaSentence: "Working mechanism is described accurately", Marks: 2},
			{CriteriaSentence: "A relevant example or use case is mentioned", Marks: 1},
			{CriteriaSentence: "Trade-offs or comparisons are mentioned where applicable", Marks: 1},
		},
	},
	{
		Id:       "fallback",
		Subject:  "General",
		Keywords: []string{},
		MaxMarks: 5,
		Criteria: []Criterion{
			{CriteriaSentence: "Answer is relevant to the question asked", Marks: 1},
			{CriteriaSentence: "Key points are covered adequately", Marks: 2},
			{CriteriaSentence: "Explanation is clear and logical", Marks: 1},
			{CriteriaSentence: "Language quality and structure is good", Marks: 1},
		},
	},
}