package day7

import "testing"

func TestTopologicalSort(t *testing.T) {
	tests := []struct {
		name    string
		edges   [][2]string
		want    []string
		wantErr bool
	}{
		{
			name: "empty graph",
			want: []string{},
		},
		{
			name: "single edge",
			edges: [][2]string{
				{"A", "B"},
			},
			want: []string{"A", "B"},
		},
		{
			name: "linear dependencies",
			edges: [][2]string{
				{"A", "B"},
				{"B", "C"},
				{"C", "D"},
			},
			want: []string{"A", "B", "C", "D"},
		},
		{
			name: "multiple dependencies",
			edges: [][2]string{
				{"A", "C"},
				{"B", "C"},
				{"C", "D"},
			},
			want: []string{"A", "B", "C", "D"},
		},
		{
			name: "diamond dependencies",
			edges: [][2]string{
				{"A", "B"},
				{"A", "C"},
				{"B", "D"},
				{"C", "D"},
			},
			want: []string{"A", "B", "C", "D"},
		},
		{
			name: "disconnected components",
			edges: [][2]string{
				{"A", "B"},
				{"C", "D"},
			},
			want: []string{"A", "B", "C", "D"},
		},
		{
			name: "simple cycle",
			edges: [][2]string{
				{"A", "B"},
				{"B", "C"},
				{"C", "A"},
			},
			wantErr: true,
		},
		{
			name: "self loop",
			edges: [][2]string{
				{"A", "A"},
			},
			wantErr: true,
		},
		{
			name: "cycle with acyclic component",
			edges: [][2]string{
				{"A", "B"},
				{"B", "C"},
				{"C", "A"},
				{"D", "E"},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGraph()

			for _, edge := range tt.edges {
				g.AddEdge(edge[0], edge[1], [2]int{0, 0})
			}

			got, err := g.TopologicalSort()

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(got) != len(tt.want) {
				t.Fatalf("expected %d nodes, got %d: %v",
					len(tt.want), len(got), got)
			}

			positions := make(map[string]int)

			for i, node := range got {
				if _, exists := positions[node]; exists {
					t.Fatalf("duplicate node: %s", node)
				}

				positions[node] = i
			}

			for _, node := range tt.want {
				if _, exists := positions[node]; !exists {
					t.Errorf("missing node: %s", node)
				}
			}

			for _, edge := range tt.edges {
				from, to := edge[0], edge[1]

				if positions[from] >= positions[to] {
					t.Errorf(
						"invalid dependency order: %s must come before %s; got %v",
						from, to, got,
					)
				}
			}
		})
	}
}
