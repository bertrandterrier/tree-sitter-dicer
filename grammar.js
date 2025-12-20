/**
 * @file Process-enforcable expressions language (PEEL) and DSL for dice-brased tabletop events
 * @author Immanuel Stemmert <bertrandterrier@devmule.net>
 * @license GPLv2
 */

/// <reference types="tree-sitter-cli/dsl" />
// @ts-check

module.exports = grammar({
  name: "dicer",

  rules: {
    // TODO: add the actual grammar rules
    source_file: $ => "hello"
  }
});
