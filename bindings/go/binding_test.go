package tree_sitter_dicer_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_dicer "github.com/bertrandterrier/tree-sitter-dicer/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_dicer.Language())
	if language == nil {
		t.Errorf("Error loading Dicer grammar")
	}
}
