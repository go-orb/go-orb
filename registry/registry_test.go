package registry

import "testing"

func TestServiceNodeValid(t *testing.T) {
	valid := ServiceNode{Name: "com.example.svc", Node: "http", Scheme: "http", Network: "tcp"}

	err := valid.Valid()
	if err != nil {
		t.Errorf("expected the node to be valid, got: %v", err)
	}

	tests := []struct {
		name string
		mod  func(*ServiceNode)
	}{
		{"empty name", func(n *ServiceNode) { n.Name = "" }},
		{"empty node", func(n *ServiceNode) { n.Node = "" }},
		{"empty scheme", func(n *ServiceNode) { n.Scheme = "" }},
		{"space in name", func(n *ServiceNode) { n.Name = "com example" }},
		{"underscore in node", func(n *ServiceNode) { n.Node = "http_1" }},
		// isValidNameText ranged over runes and truncated them to a byte,
		// 'Ů' became 'n' and passed.
		{"unicode in name", func(n *ServiceNode) { n.Name = "com.example.sŮvc" }},
		{"unicode in region", func(n *ServiceNode) { n.Region = "eu-Ůest" }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			node := valid
			test.mod(&node)

			err := node.Valid()
			if err == nil {
				t.Error("expected the node to be invalid")
			}
		})
	}
}
