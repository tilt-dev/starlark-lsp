package query

import (
	"fmt"
	"strings"

	sitter "github.com/odvcencio/gotreesitter"
)

func MustQuery(pattern string, lang *sitter.Language) *sitter.Query {
	q, err := sitter.NewQuery(pattern, lang)
	if err != nil {
		panic(fmt.Errorf("invalid query pattern %q: %w", strings.TrimSpace(pattern), err))
	}
	return q
}

type MatchFunc func(match sitter.QueryMatch) bool

// Query executes a Tree-sitter S-expression query against a subtree and invokes
// matchFn on each result.
func Query(node *sitter.Node, source []byte, pattern string, matchFn MatchFunc) {
	q := MustQuery(pattern, LanguagePython)
	qc := q.Exec(node, LanguagePython, source)
	for m, hasMatch := qc.NextMatch(); hasMatch; m, hasMatch = qc.NextMatch() {
		if !matchFn(m) {
			return
		}
	}
}

func HasAncestor(node *sitter.Node, compfn func(*sitter.Node) bool) bool {
	for ; node != nil; node = node.Parent() {
		if compfn(node) {
			return true
		}
	}
	return false
}
