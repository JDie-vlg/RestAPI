package models

type Task struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Done     bool   `json:"done"`
	CreateAt string `json:"create_at,omitempty"`
}

func (t *Task) Validate() bool {
	return t.Title != "" && len(t.Title) > 0
}
