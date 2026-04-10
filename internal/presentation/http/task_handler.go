package http

import (
	"OnionArch/internal/application"
	"OnionArch/internal/application/dto"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	service *application.TaskService
}

func NewTaskHandler(service *application.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

// GetTasks godoc
// @Summary      List all tasks
// @Tags         tasks
// @Produce      json
// @Success      200  {object}  dto.TaskListAPIResponse
// @Failure      500  {object}  dto.PlainAPIResponse
// @Router       /tasks [get]
func (h *TaskHandler) GetTasks(c *gin.Context) {
	tasks, err := h.service.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.NewSuccessResponse(tasks, "Tasks retrieved successfully"))
}

// GetTaskById godoc
// @Summary      Get a task
// @Tags         tasks
// @Produce      json
// @Param        id   path      string  true  "Task ID"
// @Success      200  {object}  dto.TaskItemAPIResponse
// @Failure      500  {object}  dto.PlainAPIResponse
// @Router       /tasks/{id} [get]
func (h *TaskHandler) GetTaskById(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))

	task, err := h.service.GetTaskById(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.NewSuccessResponse(task, "Task retrieved successfully"))
}

// AddTask godoc
// @Summary      Create a task
// @Description  Creates a new task with the provided title and description
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        task  body      dto.CreateTaskRequest  true  "Task Creation Data"
// @Success      201   {object}  dto.PlainAPIResponse
// @Failure      400   {object}  dto.PlainAPIResponse
// @Router       /tasks [post]
func (h *TaskHandler) AddTask(c *gin.Context) {
	var request dto.CreateTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(err.Error()))
		return
	}

	if err := h.service.CreateTask(request); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, dto.NewSuccessResponse[any](nil, "Task created successfully"))
}

// UpdateTask godoc
// @Summary      Update task description
// @Description  Updates the description of an existing task by ID
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        id    path      string                 true  "Task ID"
// @Param        task  body      dto.CreateTaskRequest  true  "Updated Task Description"
// @Success      200   {object}  dto.PlainAPIResponse
// @Failure      400   {object}  dto.PlainAPIResponse
// @Failure      404   {object}  dto.PlainAPIResponse
// @Router       /tasks/{id} [put]
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id := c.Param("id")
	var req dto.CreateTaskRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse("Invalid JSON"))
		return
	}

	if err := h.service.UpdateTaskDescription(id, req.Description); err != nil {
		c.JSON(http.StatusNotFound, dto.NewErrorResponse(err.Error()))
		return
	}

	c.JSON(http.StatusOK, dto.NewSuccessResponse[any](nil, "Task updated successfully"))
}

func (h *TaskHandler) RegisterRoutes(rg *gin.RouterGroup) {
	tasks := rg.Group("/tasks")
	{
		tasks.GET("", h.GetTasks)
		tasks.POST("", h.AddTask)
		tasks.GET("/:id", h.GetTaskById)
		tasks.PUT("/:id", h.UpdateTask)
	}
}
