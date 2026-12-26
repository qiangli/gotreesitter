//go:build grammar_blobs_bashy && !grammar_blobs_external && !grammar_set_core

package grammars

import (
	"testing"

	"github.com/odvcencio/gotreesitter"
)

// Every language bashy's code tools load must be in the reduced set.
func TestBashyBlobsLoadEveryUsedLanguage(t *testing.T) {
	used := map[string]func() *gotreesitter.Language{
		"c": CLanguage, "c_sharp": CSharpLanguage, "cpp": CppLanguage, "elixir": ElixirLanguage,
		"go": GoLanguage, "java": JavaLanguage, "javascript": JavascriptLanguage, "julia": JuliaLanguage,
		"kotlin": KotlinLanguage, "lua": LuaLanguage, "objc": ObjcLanguage, "php": PhpLanguage,
		"powershell": PowershellLanguage, "python": PythonLanguage, "ruby": RubyLanguage, "rust": RustLanguage,
		"scala": ScalaLanguage, "swift": SwiftLanguage, "tsx": TsxLanguage, "typescript": TypescriptLanguage,
		"verilog": VerilogLanguage, "zig": ZigLanguage,
	}
	for name, load := range used {
		if load() == nil {
			t.Errorf("%s: not loaded", name)
		}
	}
	files, err := grammarBlobFS.ReadDir("grammar_blobs")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != len(used) {
		t.Errorf("%d grammar files embedded, want %d", len(files), len(used))
	}
}
