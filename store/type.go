package store

type Todo struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type TodoRes struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}
