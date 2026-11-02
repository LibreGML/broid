package abuse

import "testing"

func TestEditsShareChatBudget(t *testing.T) {
	b := budgets("PATCH", "/api/conversations/:id/messages/:messageId/text", "1")
	if len(b) != 1 || b[0].name != "chat" || b[0].maximum != 120 || b[0].seconds != 60 {
		t.Fatal("text edits bypass chat budget")
	}
}
