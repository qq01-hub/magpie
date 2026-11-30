package library

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestInstructionsRevisionFollowsSavedText(t *testing.T) {
	sandbox(t)

	first := "# Baseline"
	ok(t)(SaveInstructions(InstructionsChange{Shared: &first}))
	before, err := ReadInstructions()
	if err != nil {
		t.Fatal(err)
	}
	if len(before.Sets) == 0 || before.Sets[0].Revision == "" {
		t.Fatalf("the default set has no revision: %+v", before.Sets)
	}

	second := "# Newer CLI revision"
	ok(t)(SaveInstructions(InstructionsChange{Shared: &second}))
	after, err := ReadInstructions()
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Sets) == 0 || after.Sets[0].Revision == before.Sets[0].Revision {
		t.Fatalf("the revision did not follow the text: before %q, after %+v", before.Sets[0].Revision, after.Sets)
	}
}

func TestSaveInstructionsRejectsStaleRevision(t *testing.T) {
	sandbox(t)

	baseline := "# Baseline"
	ok(t)(SaveInstructions(InstructionsChange{Shared: &baseline}))
	before, err := ReadInstructions()
	if err != nil {
		t.Fatal(err)
	}

	newer := "# Newer CLI revision"
	ok(t)(SaveInstructions(InstructionsChange{Shared: &newer}))
	draft := baseline + "\nUI draft from the baseline"
	_, err = SaveInstructions(InstructionsChange{
		Texts:     map[string]*string{defaultSet: &draft},
		Revisions: map[string]string{defaultSet: before.Sets[0].Revision},
	})
	var conflict *InstructionsConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("stale draft save error = %v, want *InstructionsConflictError", err)
	}

	after, err := ReadInstructions()
	if err != nil {
		t.Fatal(err)
	}
	if after.Shared != newer {
		t.Fatalf("stale draft overwrote the CLI text: %q", after.Shared)
	}

	_, err = SaveInstructions(InstructionsChange{
		Texts:     map[string]*string{defaultSet: &draft},
		Revisions: map[string]string{defaultSet: before.Sets[0].Revision},
		Overwrite: []string{defaultSet},
	})
	if err != nil {
		t.Fatalf("explicit overwrite: %v", err)
	}
	after, err = ReadInstructions()
	if err != nil {
		t.Fatal(err)
	}
	if after.Shared != draft {
		t.Fatalf("explicit overwrite wrote %q, want the draft %q", after.Shared, draft)
	}
}

func TestSaveInstructionsDoesNotReadAnUnreadableSetAsEmpty(t *testing.T) {
	sandbox(t)

	baseline := "# Baseline"
	ok(t)(SaveInstructions(InstructionsChange{Shared: &baseline}))
	before, err := ReadInstructions()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(setPath(defaultSet)); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(setPath(defaultSet), 0o755); err != nil {
		t.Fatal(err)
	}

	draft := "# Draft"
	_, err = SaveInstructions(InstructionsChange{
		Texts:     map[string]*string{defaultSet: &draft},
		Revisions: map[string]string{defaultSet: before.Sets[0].Revision},
	})
	var conflict *InstructionsConflictError
	if errors.As(err, &conflict) {
		t.Fatalf("an unreadable set was judged as changed: %v", err)
	}
	if err == nil || !strings.Contains(err.Error(), "reading instruction set") {
		t.Fatalf("unreadable set error = %v", err)
	}
}

func TestInstructionChangesUseCrossProcessLock(t *testing.T) {
	sandbox(t)
	was := instructionFileLock
	t.Cleanup(func() { instructionFileLock = was })
	locked := make(chan string, 1)
	instructionFileLock = func(path string, _ time.Duration) (func(), bool) {
		locked <- path
		return func() {}, true
	}

	text := "# Locked"
	ok(t)(SaveInstructions(InstructionsChange{Shared: &text}))
	select {
	case got := <-locked:
		if want := path() + ".instructions.lock"; got != want {
			t.Fatalf("locked %q, want %q", got, want)
		}
	default:
		t.Fatal("the instruction change did not take the cross-process lock")
	}
}
