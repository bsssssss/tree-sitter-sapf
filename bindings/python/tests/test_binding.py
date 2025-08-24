from unittest import TestCase

import tree_sitter
import tree_sitter_sapf


class TestLanguage(TestCase):
    def test_can_load_grammar(self):
        try:
            tree_sitter.Language(tree_sitter_sapf.language())
        except Exception:
            self.fail("Error loading sapf grammar")
