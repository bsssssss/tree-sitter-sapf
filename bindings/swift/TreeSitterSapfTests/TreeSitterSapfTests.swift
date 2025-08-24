import XCTest
import SwiftTreeSitter
import TreeSitterSapf

final class TreeSitterSapfTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_sapf())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading sapf grammar")
    }
}
