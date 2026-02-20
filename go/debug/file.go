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
	FileName string  // Filename
	imports  []*File // File's this file imports
	importer []*File // File's importing this File
}

func NewFile(fileName string) *File {
	return &File{FileName: fileName}
}

func (f *File) String() string {
	if f == nil {
		return ""
	}
	return f.FileName
}

func (f *File) Imports(b *File) {
	if f != nil && b != nil && f != b {
		f.imports = util.AppendIfNotPresent(f.imports, b)
	}
}

func (f *File) OpenedBy(b *File) {
	if f != nil && b != nil && f != b {
		f.importer = util.AppendIfNotPresent(f.importer, b)
	}
}

func (log *LogFile) reportFiles(s util.ReportSection) {
	s.Headers("File", "Opens", "Opened by").
		SetLeft(0).
		SetLeft(1).
		SetLeft(2)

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

		lOpen, lBy := len(file.imports), len(file.importer)
		lMax := max(lOpen, lBy)
		for i := 0; i < lMax; i++ {
			opens, opened := "", ""
			if i < lOpen { //&& !SkipFile(file.imports[i].FileName) {
				opens = filepath.Base(file.imports[i].String())
			}

			if i < lBy { //&& !SkipFile(file.importer[i].FileName) {
				opened = filepath.Base(file.importer[i].String())
			}

			s.Append(k, opens, opened)
			k = ""
		}

		// Handle a file which imports no non-skipped file
		if k != "" {
			s.Append(k, "", "")
		}
	}
}
