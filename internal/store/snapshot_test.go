package store

import "testing"

func TestStore_SnapshotIsIndependent(t *testing.T) {
	s := New()
	defer s.Close()

	s.Set("string", "one", 0)
	if _, err := s.RPush("list", "a"); err != nil {
		t.Fatalf("RPush() error = %v", err)
	}
	if _, err := s.HSet("hash", "f", "v"); err != nil {
		t.Fatalf("HSet() error = %v", err)
	}
	if _, err := s.ZAdd("zset", 1, "m"); err != nil {
		t.Fatalf("ZAdd() error = %v", err)
	}

	snapshot := s.Snapshot()

	s.Set("string", "two", 0)
	if _, err := s.RPush("list", "b"); err != nil {
		t.Fatalf("RPush() error = %v", err)
	}
	if _, err := s.HSet("hash", "f", "changed"); err != nil {
		t.Fatalf("HSet() error = %v", err)
	}
	if _, err := s.ZAdd("zset", 2, "m"); err != nil {
		t.Fatalf("ZAdd() error = %v", err)
	}

	for _, entry := range snapshot {
		switch entry.Key {
		case "string":
			if entry.String != "one" {
				t.Errorf("snapshot string = %q, want one", entry.String)
			}
		case "list":
			if len(entry.List) != 1 || entry.List[0] != "a" {
				t.Errorf("snapshot list = %v, want [a]", entry.List)
			}
		case "hash":
			if len(entry.Hash) != 1 || entry.Hash[0].Value != "v" {
				t.Errorf("snapshot hash = %v, want f=v", entry.Hash)
			}
		case "zset":
			if len(entry.ZSet) != 1 || entry.ZSet[0].Score != 1 {
				t.Errorf("snapshot zset = %v, want m=1", entry.ZSet)
			}
		}
	}
}
