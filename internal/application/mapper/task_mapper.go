package mapper

import (
	"OnionArch/internal/application/dto"
	"OnionArch/internal/domain/task"
)

func TaskEntityToDto(t *task.Task) *dto.TaskResponse {
	resp := &dto.TaskResponse{
		TaskId: t.ID,
		Title:  t.Title,
		Status: t.Status.String(),
	}

	if t.AssigneeId != nil {
		resp.AssigneeId = t.AssigneeId
	}

	return resp
}
