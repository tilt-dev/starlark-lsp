package query

import (
	_ "embed"

	sitter "github.com/odvcencio/gotreesitter"
)

func LeafNodes(node *sitter.Node) []*sitter.Node {
	nodes := []*sitter.Node{}
	Query(node, nil, `_ @node`, func(match sitter.QueryMatch) bool {
		for _, c := range match.Captures {
			if c.Node.Type(LanguagePython) == NodeTypeIdentifier ||
				(c.Node.ChildCount() == 0 &&
					(c.Node.Parent() == nil || c.Node.Parent().Type(LanguagePython) != NodeTypeIdentifier)) {
				nodes = append(nodes, c.Node)
			}
		}
		return true
	})
	return nodes
}

func LoadStatements(input []byte, tree *sitter.Tree) []*sitter.Node {
	nodes := []*sitter.Node{}
	Query(tree.RootNode(), input, `(call) @call`, func(match sitter.QueryMatch) bool {
		for _, c := range match.Captures {
			id := c.Node.ChildByFieldName("function", LanguagePython)
			name := id.Text(input)
			if name == "load" {
				nodes = append(nodes, c.Node)
			}
		}
		return true
	})
	return nodes
}
