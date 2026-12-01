package agent

import (
	"testing"

	"github.com/yetone/magpie/internal/usage"
)

func TestInfinitaryClient(t *testing.T) {
	var client *Agent
	for _, a := range Clients() {
		if a.ID == "infinitary" {
			client = a
			break
		}
	}
	if client == nil {
		t.Fatal("Infinitary isn't among the clients")
	}
	if client.Name != "Infinitary" || client.Icon != "infinitary-color" {
		t.Fatalf("Infinitary is %q with icon %q", client.Name, client.Icon)
	}
	if got := usage.AgentOf("Infinitary/1.2.3"); got != client.ID {
		t.Fatalf("Infinitary/1.2.3 is %q, want %q", got, client.ID)
	}
}
