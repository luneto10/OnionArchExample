package dto

type TaskResponse struct {
	TaskId     string  `json:"task_id"`
	Title      string  `json:"title"`
	Status     string  `json:"status"`
	AssigneeId *string `json:"assignee_id"`
}

type CreateTaskRequest struct {
	Title       string
	Description string
}
