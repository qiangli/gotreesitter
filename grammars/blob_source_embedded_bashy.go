//go:build grammar_blobs_bashy && !grammar_blobs_external && !grammar_set_core

package grammars

import "embed"

// Only the languages that bashy's code tools use (yoke/pkg/treesitter and gfy).
// Every other language stays registered, and loading it reports a missing file.
//
//go:embed grammar_blobs/c.bin
//go:embed grammar_blobs/c_sharp.bin
//go:embed grammar_blobs/cpp.bin
//go:embed grammar_blobs/elixir.bin
//go:embed grammar_blobs/go.bin
//go:embed grammar_blobs/java.bin
//go:embed grammar_blobs/javascript.bin
//go:embed grammar_blobs/julia.bin
//go:embed grammar_blobs/kotlin.bin
//go:embed grammar_blobs/lua.bin
//go:embed grammar_blobs/objc.bin
//go:embed grammar_blobs/php.bin
//go:embed grammar_blobs/powershell.bin
//go:embed grammar_blobs/python.bin
//go:embed grammar_blobs/ruby.bin
//go:embed grammar_blobs/rust.bin
//go:embed grammar_blobs/scala.bin
//go:embed grammar_blobs/swift.bin
//go:embed grammar_blobs/tsx.bin
//go:embed grammar_blobs/typescript.bin
//go:embed grammar_blobs/verilog.bin
//go:embed grammar_blobs/zig.bin
var grammarBlobFS embed.FS

func readGrammarBlob(blobName string) (grammarBlob, error) {
	data, err := grammarBlobFS.ReadFile("grammar_blobs/" + blobName)
	if err != nil {
		return grammarBlob{}, err
	}
	return grammarBlob{data: data}, nil
}
