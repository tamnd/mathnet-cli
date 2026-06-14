package mathnet

// Problem is one olympiad math problem from the MathNet dataset.
type Problem struct {
	Rank        int    `json:"rank"`
	ID          string `json:"id"`
	Country     string `json:"country"`
	Competition string `json:"competition"`
	Problem     string `json:"problem"`
	Language    string `json:"language"`
	Type        string `json:"type"`
	Answer      string `json:"answer,omitempty"`
	URL         string `json:"url"`
}

// wire types for the HuggingFace datasets-server API

type rowsResponse struct {
	Rows []struct {
		RowIdx int `json:"row_idx"`
		Row    struct {
			ID          string `json:"id"`
			Problem     string `json:"problem_markdown"`
			Country     string `json:"country"`
			Competition string `json:"competition"`
			Language    string `json:"language"`
			Type        string `json:"problem_type"`
			Answer      string `json:"final_answer"`
		} `json:"row"`
	} `json:"rows"`
	NumRowsTotal int `json:"num_rows_total"`
}
