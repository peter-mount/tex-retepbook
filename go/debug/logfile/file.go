package logfile

import (
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
)

type File struct {
	fileName    string           // Filename
	relFileName string           // relative filename
	imports     util.List[*File] // File's this file imports
	importer    util.List[*File] // File's importing this File
}

func NewFile(fileName string) *File {
	return &File{fileName: fileName}
}

func FileSkip(f *File) bool {
	return f == nil || SkipFile(f.fileName)
}

func FileNoSkip(f *File) bool {
	return f != nil && !SkipFile(f.fileName)
}

func (f *File) FileName() string {
	if f == nil {
		return ""
	}
	return f.fileName
}

func (f *File) RelFileName() string {
	if f == nil {
		return ""
	}
	if f.relFileName == "" {
		f.relFileName = util.StripCWD(f.FileName())
	}
	return f.relFileName
}

func (f *File) Imports(b *File) {
	if f != nil && b != nil && f != b {
		f.imports.AddIfNotPresent(b)
	}
}

func (f *File) OpenedBy(b *File) {
	if f != nil && b != nil && f != b {
		f.importer.AddIfNotPresent(b)
	}
}

type FileList struct {
	Sep    bool
	File   string
	Opens  string
	Opened string
}

func (log *LogFile) filesOpened(p dataset.DataRowConsumer) {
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

			found := false
			imports := file.imports.Search(FileNoSkip)
			importer := file.importer.Search(FileNoSkip)
			for !(imports.IsEmpty() && importer.IsEmpty()) {
				found = true
				p(k, imports.RemoveFirst().RelFileName(), importer.RemoveFirst().RelFileName())
			}

			// Handle a file which imports no non-skipped file
			if !found {
				p(k, "", "")
			}

			return nil
		})
}
func (log *LogFile) reportFiles() []FileList {
	//s.SetHeaders("File", "Opens", "Opened by")

	if log.texFiles.IsEmpty() {
		return nil
	}

	var r []FileList

	first := true
	_ = log.texFiles.ForEachSliceStable(
		util.StripCWDSlicer,
		func(k string, file *File) error {
			if SkipFile(k) {
				return nil
			}

			sep := !first
			first = false

			k = util.StripCWD(k)

			imports := file.imports.Search(FileNoSkip)
			importer := file.importer.Search(FileNoSkip)
			for !(imports.IsEmpty() && importer.IsEmpty()) {
				r = append(r, FileList{
					Sep:    sep,
					File:   k,
					Opens:  imports.RemoveFirst().RelFileName(),
					Opened: importer.RemoveFirst().RelFileName(),
				})
				k = ""
				sep = false
			}

			// Handle a file which imports no non-skipped file
			if k != "" {
				r = append(r, FileList{Sep: sep, File: k})
			}

			return nil
		})

	return r
}
