package query

import (
	"fmt"
	"strconv"
	"strings"

	sitter "github.com/odvcencio/gotreesitter"
	"go.lsp.dev/protocol"
)

// Unquote returns the decoded contents of a string node. It also accepts
// a module, block, or expression statement containing a string as its first child.
func Unquote(input []byte, n *sitter.Node) string {
done:
	for {
		switch n.Type(LanguagePython) {
		case NodeTypeModule,
			NodeTypeBlock,
			NodeTypeExpressionStatement:
			n = n.Child(0)
		case NodeTypeString:
			break done
		default:
			panic(fmt.Errorf("[Unquote:bug:unexpected node: %s: %s]", n.Type(LanguagePython), n.Text(input)))
		}
	}

	startDelim := n.Child(0)
	endDelim := n.Child(n.ChildCount() - 1)
	offset := startDelim.EndByte()
	end := endDelim.StartByte()

	var decoded []byte
	for i := 1; i < n.ChildCount()-1; i++ {
		content := n.Child(i)
		if content.Type(LanguagePython) != "string_content" {
			continue
		}
		for j := 0; j < content.NamedChildCount(); j++ {
			escape := content.NamedChild(j)
			if escape.Type(LanguagePython) != "escape_sequence" {
				continue
			}
			decoded = append(decoded, input[offset:escape.StartByte()]...)
			sequence := escape.Text(input)
			// Ignore backslash-newline continuations, as required by Starlark.
			if sequence != "\\\n" {
				value, _ := strconv.Unquote(`"` + sequence + `"`)
				decoded = append(decoded, value...)
			}
			offset = escape.EndByte()
		}
	}
	if offset < end {
		decoded = append(decoded, input[offset:end]...)
	}
	return string(decoded)
}

func nodeTypeToSymbolKind(n *sitter.Node) protocol.SymbolKind {
	switch n.Type(LanguagePython) {
	case "true":
		return protocol.SymbolKindBoolean
	case "false":
		return protocol.SymbolKindBoolean
	case "list":
		return protocol.SymbolKindArray
	case "dictionary":
		return protocol.SymbolKindObject
	case "integer":
		return protocol.SymbolKindNumber
	case "float":
		return protocol.SymbolKindNumber
	case "none":
		return protocol.SymbolKindNull
	case "string":
		return protocol.SymbolKindString
	case "function_definition":
		return protocol.SymbolKindFunction
	}
	return 0
}

func pythonTypeToSymbolKind(doc DocumentContent, n *sitter.Node) protocol.SymbolKind {
	// if the type has a subscript like 'List[str]', use 'List' as the type
	if n.ChildCount() > 0 && n.Child(0).Type(LanguagePython) == "subscript" {
		n = n.Child(0).ChildByFieldName("value", LanguagePython)
	}
	t := strings.ToLower(doc.Content(n))
	switch t {
	case "str", "string", "bytes":
		return protocol.SymbolKindString
	case "list", "tuple":
		return protocol.SymbolKindArray
	case "callable":
		return protocol.SymbolKindFunction
	case "dict", "any":
		return protocol.SymbolKindObject
	case "int", "float":
		return protocol.SymbolKindNumber
	case "bool":
		return protocol.SymbolKindBoolean
	}
	return 0
}
