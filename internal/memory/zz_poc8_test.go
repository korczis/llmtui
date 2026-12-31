package memory

import "testing"

func TestPOC60_NonLatinNeverMatches(t *testing.T) {
	ru := []Snippet{{Text: "Сервер базы данных находится в Праге"}}
	en := []Snippet{{Text: "Database server is located in Prague"}}
	a, b := Relevant(ru, "Где находится сервер базы данных?", 3), Relevant(en, "Where is the database server located?", 3)
	if len(a) != 0 || len(b) != 1 {
		t.Fatalf("NOT REPRODUCED %d %d", len(a), len(b))
	}
	t.Log("PROVEN: the same question finds the English note and not the Russian one")
}
