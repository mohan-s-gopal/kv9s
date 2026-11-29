package redis

import "testing"

func TestIsReadOnlyCommand(t *testing.T) {
	cases := []struct {
		cmd  string
		args []string
		want bool
	}{
		{"GET", []string{"k"}, true},
		{"get", []string{"k"}, true},
		{"HGETALL", []string{"k"}, true},
		{"SET", []string{"k", "v"}, false},
		{"DEL", []string{"k"}, false},
		{"EXPIRE", []string{"k", "10"}, false},
		{"FLUSHALL", nil, false},
		{"FLUSHDB", nil, false},
		{"EVAL", []string{"return 1", "0"}, false},
		{"SELECT", []string{"1"}, false},
		{"CONFIG", []string{"GET", "maxmemory"}, true},
		{"CONFIG", []string{"SET", "maxmemory", "1"}, false},
		{"CONFIG", nil, false},
		{"CLIENT", []string{"LIST"}, true},
		{"CLIENT", []string{"KILL", "id", "1"}, false},
		{"SLOWLOG", []string{"GET"}, true},
		{"SLOWLOG", []string{"RESET"}, false},
		{"MEMORY", []string{"USAGE", "k"}, true},
		{"MEMORY", []string{"PURGE"}, false},
		{"", nil, false},
	}
	for _, c := range cases {
		if got := IsReadOnlyCommand(c.cmd, c.args); got != c.want {
			t.Errorf("IsReadOnlyCommand(%q, %v) = %v, want %v", c.cmd, c.args, got, c.want)
		}
	}
}
