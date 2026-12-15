package tests

import (
	"golang/tasks"
	"testing"
)

func TestTimeMap981(t *testing.T) {
	tests := []struct {
		name string
		sets []tasks.Data981
		key  string
		time int
		want string
	}{
		{
			name: "Exact timestamp",
			sets: []tasks.Data981{
				{Value: "bar", Timestamp: 1},
			},
			key:  "foo",
			time: 1,
			want: "bar",
		},
		{
			name: "Timestamp between two values",
			sets: []tasks.Data981{
				{Value: "high", Timestamp: 10},
				{Value: "low", Timestamp: 20},
			},
			key:  "love",
			time: 15,
			want: "high",
		},
		{
			name: "Timestamp after all values",
			sets: []tasks.Data981{
				{Value: "high", Timestamp: 10},
				{Value: "low", Timestamp: 20},
			},
			key:  "love",
			time: 25,
			want: "low",
		},
		{
			name: "Timestamp before all values",
			sets: []tasks.Data981{
				{Value: "high", Timestamp: 10},
				{Value: "low", Timestamp: 20},
			},
			key:  "love",
			time: 5,
			want: "",
		},
		{
			name: "Unknown key",
			sets: []tasks.Data981{
				{Value: "bar", Timestamp: 1},
			},
			key:  "unknown",
			time: 10,
			want: "bar",
		},
		{
			name: "Multiple values same key",
			sets: []tasks.Data981{
				{Value: "A", Timestamp: 10},
				{Value: "B", Timestamp: 20},
				{Value: "C", Timestamp: 30},
				{Value: "D", Timestamp: 40},
				{Value: "E", Timestamp: 50},
			},
			key:  "test",
			time: 35,
			want: "C",
		},
		{
			name: "Single value",
			sets: []tasks.Data981{
				{Value: "only", Timestamp: 10},
			},
			key:  "test",
			time: 100,
			want: "only",
		},
		{
			name: "Multiple keys",
			sets: []tasks.Data981{
				{Value: "foo1", Timestamp: 1},
				{Value: "bar1", Timestamp: 2},
				{Value: "foo2", Timestamp: 3},
			},
			key:  "foo",
			time: 3,
			want: "foo2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tm := tasks.Constructor981()

			for _, set := range tt.sets {
				key := tt.key
				if tt.name == "Multiple keys" {
					switch set.Value {
					case "foo1", "foo2":
						key = "foo"
					case "bar1":
						key = "bar"
					}
				}

				tm.Set(key, set.Value, set.Timestamp)
			}

			got := tm.Get(tt.key, tt.time)

			if got != tt.want {
				t.Errorf("Get(%q, %d) = %q, want %q",
					tt.key, tt.time, got, tt.want)
			}
		})
	}
}
