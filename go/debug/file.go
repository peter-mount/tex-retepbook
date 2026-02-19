package debug

import (
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"path/filepath"
)

var (
	//pFileName      int
	//pFileExtension int
	fileNameRegexp = regex.New().
		//
		Append(`\(`).
		Group(nil). //&pFileName).
		Append(`\.?/`).
		Append(`[-0-9a-zA-Z/_\.]+`).
		Group(nil /*&pFileExtension*/).Append(`\.`).Append(`[-0-9a-z_]+`).End().
		End(). // pFileName
		MustCompile()
)

type File struct {
	FileName string
	imports  []*File
}

func (f *File) String() string {
	if f == nil {
		return "nil"
	}
	return f.FileName
}

func (f *File) Imports(b *File) {
	if f != nil && b != nil && f != b {
		f.imports = append(f.imports, b)
	}
}

func (log *LogFile) reportFiles(s util.ReportSection) {
	s.Headers("File", "Imports").
		SetLeft(0).
		SetLeft(1)

	if len(log.texFiles) == 0 {
		return
	}

	// files map of files by package name, packageNames used to get sorted keys
	packageNames := make(util.Counter)
	files := make(map[string]*File)
	for k, v := range log.texFiles {
		k = filepath.Base(k)
		packageNames.Increment(k)
		files[k] = v
	}

	for _, k := range packageNames.Keys() {
		if SkipFile(k) {
			continue
		}

		file := files[k]
		k = filepath.Base(k)

		for _, e := range file.imports {
			if !SkipFile(e.FileName) {
				s.Append(k, util.StripCWD(e.FileName))
				k = ""
			}
		}

		// Handle a file which imports no non-skipped file
		if k != "" {
			s.Append(k, "")
		}
	}
}
