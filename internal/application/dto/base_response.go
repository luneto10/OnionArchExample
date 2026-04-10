package dto

// TaskListAPIResponse, TaskItemAPIResponse, and PlainAPIResponse duplicate the JSON
// shape of APIResponse[T] for swag, which cannot resolve generic type parameters in
// @Success / @Failure comments.

type TaskListAPIResponse struct {
	Success bool           `json:"success"`
	Message string         `json:"message"`
	Data    []TaskResponse `json:"data"`
}

type TaskItemAPIResponse struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    TaskResponse `json:"data"`
}

type PlainAPIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

type APIResponse[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

func NewSuccessResponse[T any](data T, Message string) APIResponse[T] {
	return APIResponse[T]{
		Success: true,
		Message: Message,
		Data:    data,
	}
}

func NewErrorResponse(message string) APIResponse[any] {
	return APIResponse[any]{
		Success: false,
		Message: message,
	}
}
