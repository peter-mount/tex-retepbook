package debug

import (
	"github.com/peter-mount/retep/go/util"
)

type File struct {
	fileName string  // Filename
	imports  []*File // File's this file imports
	importer []*File // File's importing this File
}

func NewFile(fileName string) *File {
	return &File{fileName: fileName}
}

func (f *File) FileName() string {
	if f == nil {
		return ""
	}
	return f.fileName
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

	if log.texFiles.IsEmpty() {
		return
	}

	_ = log.texFiles.ForEachSliceStable(
		util.StripCWDSlicer,
		func(k string, file *File) error {
			if SkipFile(k) {
				return nil
			}

			k = util.StripCWD(k)

			lOpen, lBy := len(file.imports), len(file.importer)
			lMax := max(lOpen, lBy)
			for i := 0; i < lMax; i++ {
				opens, opened := "", ""
				if i < lOpen { //&& !SkipFile(file.imports[i].FileName) {
					opens = util.StripCWD(file.imports[i].FileName())
				}

				if i < lBy { //&& !SkipFile(file.importer[i].FileName) {
					opened = util.StripCWD(file.importer[i].FileName())
				}

				s.Append(k, opens, opened)
				k = ""
			}

			// Handle a file which imports no non-skipped file
			if k != "" {
				s.Append(k, "", "")
			}

			return nil
		})
}
