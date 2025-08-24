package tree_sitter_sapf_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_sapf "github.com/tree-sitter/tree-sitter-sapf/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_sapf.Language())
	if language == nil {
		t.Errorf("Error loading sapf grammar")
	}
}
