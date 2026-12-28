package writer

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stscoundrel/old-norwegian-dictionary-builder/parser"
)

func TestRewritingReplacesPreviousOutput(t *testing.T) {
	writers := map[string]func(string, parser.DictionaryEntries){
		"dsl": WriteDsl,
		"go":  WriteGoPackage,
		"py":  WritePythonClass,
		"rs":  WriteRustModule,
		"ts":  WriteTypeScriptModule,
	}

	for name, write := range writers {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "dictionary."+name)
			entries := parser.DictionaryEntries{{Headword: "vígmálugr", PartOfSpeech: "adj"}}
			write(path, entries)
			first, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			write(path, append(entries, parser.DictionaryEntry{Headword: "hjarn"}))
			write(path, entries)
			second, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(first, second) {
				t.Error("previous entries remain after rewriting the dictionary")
			}
		})
	}
}
