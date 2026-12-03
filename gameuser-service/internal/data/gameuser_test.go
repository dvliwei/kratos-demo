package data

import "testing"

func TestShardRouting(t *testing.T) {
	for _, tt := range []struct {
		id   int64
		want string
	}{
		{1, "tab_user_1"}, {99, "tab_user_99"}, {100, "tab_user_0"}, {101, "tab_user_1"}, {9223372036854775807, "tab_user_7"},
	} {
		got, err := userTable(tt.id)
		if err != nil || got != tt.want {
			t.Fatalf("id %d: %q %v; want %s", tt.id, got, err, tt.want)
		}
	}
	for _, id := range []int64{0, -1} {
		if _, err := userTable(id); err == nil {
			t.Fatalf("accepted %d", id)
		}
	}
}
