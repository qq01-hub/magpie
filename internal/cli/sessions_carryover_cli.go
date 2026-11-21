package cli

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/yetone/magpie/internal/sessions"
)

const sessionsCarryoverUsage = `usage: magpie sessions task set <agent:id> <task-key> <title> <next-step>
       magpie sessions task done <agent:id> <task-key>`

func sessionTask(args []string) error {
	closeTask := len(args) == 3 && args[0] == "done"
	if !closeTask && (len(args) != 5 || args[0] != "set") {
		return errors.New(sessionsCarryoverUsage)
	}
	agent, id, ok := strings.Cut(args[1], ":")
	key := strings.TrimSpace(args[2])
	if !ok || agent == "" || id == "" || key == "" {
		return errors.New(sessionsCarryoverUsage)
	}
	task := sessions.Carryover{Agent: agent, Session: id, Key: key}
	if !closeTask {
		if !sessions.Reads(agent) {
			return sessions.ErrNotRead
		}
		if _, found := sessions.Find(agent, id); !found {
			return fmt.Errorf("no session %s", args[1])
		}
		task.Title, task.Next = strings.TrimSpace(args[3]), strings.TrimSpace(args[4])
		if task.Title == "" || task.Next == "" {
			return errors.New(sessionsCarryoverUsage)
		}
	}
	return sessions.UpdateCarryover(task, closeTask, time.Now())
}
