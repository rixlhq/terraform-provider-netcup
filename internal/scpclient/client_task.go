package scpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type taskInfo struct {
	UUID    string          `json:"uuid"`
	State   string          `json:"state"`
	Message string          `json:"message"`
	Result  json.RawMessage `json:"result"`
	// ResponseError carries the actual failure reason; Message is often null.
	ResponseError *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"responseError"`
}

// failureReason joins the details the API reports for an unsuccessful task.
func (t taskInfo) failureReason() string {
	var details []string
	if t.Message != "" {
		details = append(details, t.Message)
	}
	if e := t.ResponseError; e != nil {
		if e.Message != "" && e.Message != t.Message {
			details = append(details, e.Message)
		}
		if e.Code != "" {
			details = append(details, "code "+e.Code)
		}
	}
	if len(details) == 0 {
		return "no reason reported by the SCP API"
	}
	return strings.Join(details, "; ")
}

func (c *Client) waitForTask(ctx context.Context, body []byte) ([]byte, error) {
	// VLAN updates document a bodyless 202; a nonempty body must identify
	// a task rather than silently reporting an untracked operation as complete.
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, nil
	}
	info, ok := parseTaskInfo(body)
	if !ok {
		return nil, errors.New("SCP accepted response has no usable task information")
	}

	tflog.Debug(ctx, "polling SCP task", map[string]any{
		"task_uuid": info.UUID,
	})

	if err := checkTaskState(info); err != nil || info.State == "FINISHED" {
		return taskResultBytes(info.Result), err
	}

	parent := ctx
	ctx, cancel := context.WithTimeout(parent, c.taskTimeout)
	defer cancel()

	ticker := time.NewTicker(taskPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, c.taskWaitError(parent, info.UUID)
		case <-ticker.C:
		}

		task, err := c.pollTask(ctx, info.UUID)
		if err != nil {
			if ctx.Err() != nil {
				return nil, c.taskWaitError(parent, info.UUID)
			}
			return nil, err
		}
		if err := checkTaskState(task); err != nil {
			return nil, err
		}
		if task.State == "FINISHED" {
			return taskResultBytes(task.Result), nil
		}
	}
}

// taskWaitError distinguishes an interrupted run from a task that outlived the
// configured timeout. Either way the task keeps running on the SCP side.
func (c *Client) taskWaitError(parent context.Context, uuid string) error {
	if err := parent.Err(); err != nil {
		return fmt.Errorf("stopped waiting for task %s, which may still be running: %w", uuid, err)
	}
	return fmt.Errorf("task %s is still running after %s; it continues on the server, raise scp_task_timeout to wait longer", uuid, c.taskTimeout)
}

func taskResultBytes(r json.RawMessage) []byte {
	if len(r) == 0 || bytes.Equal(r, []byte("null")) {
		return nil
	}
	return r
}

func parseTaskInfo(body []byte) (taskInfo, bool) {
	var response struct {
		taskInfo

		Nested *taskInfo `json:"taskInfo"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return taskInfo{}, false
	}
	info := response.taskInfo
	if response.Nested != nil {
		info = *response.Nested
	}
	return info, info.UUID != "" || info.State == "FINISHED"
}

func (c *Client) pollTask(ctx context.Context, uuid string) (taskInfo, error) {
	body, err := c.Get(ctx, "/api/v1/tasks/"+url.PathEscape(uuid), nil)
	if err != nil {
		return taskInfo{}, fmt.Errorf("poll task %s: %w", uuid, err)
	}

	var task taskInfo
	if err := json.Unmarshal(body, &task); err != nil {
		return taskInfo{}, fmt.Errorf("decode task %s: %w", uuid, err)
	}

	tflog.Debug(ctx, "SCP task state", map[string]any{
		"task_uuid": uuid,
		"state":     task.State,
	})

	return task, nil
}

func checkTaskState(task taskInfo) error {
	switch task.State {
	case "FINISHED", "PENDING", "RUNNING", "":
		return nil
	case "ERROR", "ROLLBACK":
		return fmt.Errorf("task %s failed: %s", task.UUID, task.failureReason())
	case "CANCELED", "WAITING_FOR_CANCEL":
		return fmt.Errorf("task %s was canceled: %s", task.UUID, task.failureReason())
	default:
		return nil
	}
}
