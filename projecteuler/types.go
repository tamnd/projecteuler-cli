package projecteuler

// Problem is the list-view record for a Project Euler problem.
type Problem struct {
	ID         int    `json:"id"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	Difficulty int    `json:"difficulty,omitempty"` // percentage (5, 10, 25, etc.)
	Solved     int    `json:"solved,omitempty"`     // number of solvers
	Published  string `json:"published,omitempty"`
}

// ProblemDetail is the full record for a Project Euler problem, including the statement.
type ProblemDetail struct {
	ID         int    `json:"id"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	Difficulty int    `json:"difficulty,omitempty"`
	Solved     int    `json:"solved,omitempty"`
	Published  string `json:"published,omitempty"`
	Statement  string `json:"statement"`
}
