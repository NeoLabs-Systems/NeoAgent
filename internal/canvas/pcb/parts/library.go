package parts

import (
	"embed"
	"io/fs"
	"strings"
	"sync"
)

//go:embed library/*.json
var library embed.FS

// Library are the parts that come along. Their records were proven with the
// datasheet of their checksum.
var Library = sync.OnceValue(func() map[string]*Record {
	files, err := fs.Glob(library, "library/*.json")
	if err != nil {
		panic("parts: " + err.Error())
	}
	out := make(map[string]*Record, len(files))
	for _, file := range files {
		text, err := library.ReadFile(file)
		if err != nil {
			panic("parts: " + err.Error())
		}
		r, err := Parse(string(text))
		if err != nil {
			panic("parts: " + file + ": " + err.Error()) // compiled in, and tested
		}
		out[strings.TrimSuffix(strings.TrimPrefix(file, "library/"), ".json")] = r
	}
	return out
})

// Text is the record of a part of the library as it was written, the pattern for new
// ones.
func Text(id string) string {
	text, err := library.ReadFile("library/" + id + ".json")
	if err != nil {
		panic("parts: " + err.Error())
	}
	return string(text)
}
