package query

import (
	"context"

	sitter "github.com/odvcencio/gotreesitter"
)

func Parse(ctx context.Context, input []byte) (*sitter.Tree, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	parser := sitter.NewParser(LanguagePython)
	parser.SetProgressCallback(func(sitter.ParseState) bool {
		return ctx.Err() != nil
	})
	tree, err := parser.ParseStrict(input)
	if ctxErr := ctx.Err(); ctxErr != nil {
		if tree != nil {
			tree.Release()
		}
		return nil, ctxErr
	}
	return tree, err
}
