package query

import (
	sitter "github.com/odvcencio/gotreesitter"
	"go.lsp.dev/protocol"
)

// The original query cursor matched keyword-argument calls structurally.
const structs = `
(assignment
  left: (identifier) @name
  right: (call
    function: (identifier)
    arguments: (argument_list
      (keyword_argument)+ @fields
    )
  )
)
`

func Struct(doc DocumentContent, node *sitter.Node) Symbol {
	symbol := Symbol{}
	Query(node, doc.Input(), structs, func(match sitter.QueryMatch) bool {
		for _, c := range match.Captures {
			switch c.Name {
			case "name":
				symbol.Name = doc.Content(c.Node)
				symbol.Kind = protocol.SymbolKindStruct
			case "fields":
				fieldNode := c.Node.ChildByFieldName("name", LanguagePython)
				symbol.Children = append(symbol.Children, Symbol{
					Name: doc.Content(fieldNode),
					Kind: protocol.SymbolKindField,
					Location: protocol.Location{
						Range: NodeRange(c.Node),
						URI:   doc.URI(),
					},
				})
			}
		}
		return true
	})
	return symbol
}
