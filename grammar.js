/**
 * @file Parser for sapf (sound as pure form)
 * @author Bsssssss <mx.bss@proton.me>
 * @license GPL
 */

/// <reference types="tree-sitter-cli/dsl" />
// @ts-check

module.exports = grammar({
  name: "sapf",

  rules: {
    // TODO: add the actual grammar rules
    source_file: $ => "hello"
  }
});
