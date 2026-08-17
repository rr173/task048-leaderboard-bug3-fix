package leaderboard

import "testing"

func TestProbe_TiedPlayersShareFirstRank(t *testing.T) {
	b := New()
	if _, _, _, err := b.Submit("alice", 100, 1); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := b.Submit("bob", 100, 2); err != nil {
		t.Fatal(err)
	}

	ent, err := b.Player("alice")
	if err != nil {
		t.Fatal(err)
	}
	if ent.Rank != 1 {
		t.Fatalf("alice rank=%d want 1 for a tie at the top", ent.Rank)
	}
}
