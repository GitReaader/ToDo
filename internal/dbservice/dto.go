package dbservice

type CreateTaskRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
