package debug

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var (
	pFileName      int
	pFileExtension int
	fileNameRegexp = regex.New().
		//
		Append(`\(`).
		Group(&pFileName).
		Append(`\.?/`).
		Append(`[-0-9a-zA-Z/_\.]+`).
		Group(&pFileExtension).Append(`\.`).Append(`[-0-9a-z_]+`).End().
		End(). // pFileName
		MustCompile()
)

type File struct {
	LineNo   int
	FileName string
	Includes []*FileImporter
}

type FileImporter struct {
	File   *File // File including this file
	LineNo int   // Line number
}

func (f *File) ImportedBy(b *File) {
	if f != nil && b != nil && f != b {
		f.Includes = append(f.Includes, &FileImporter{
			File:   b,
			LineNo: b.LineNo,
		})
	}
}

func (fi *FileImporter) String() string {
	return fmt.Sprintf("%s:%d", fi.File.GetPackageName(), fi.LineNo)
}

func StripCWD(fileName string) string {
	p, _ := filepath.Abs(fileName)

	if pwd, err := os.Getwd(); err == nil {
		if strings.HasPrefix(p, pwd) {
			p = p[len(pwd):]
			if strings.HasPrefix(p, string(filepath.Separator)) {
				p = "." + p
			}
			return p
		}
	}

	return fileName
}

func (f *File) GetPackageName() string {
	return StripCWD(f.FileName)
}

func FileUsage(a task.Task) task.Task {
	return func(ctx context.Context) error {
		log := GetLogFile(ctx)

		//if _, match := log.FindLast(fileNameRegexp); match != nil {
		if match := fileNameRegexp.FindStringSubmatch(log.CurrentLine()); match != nil {
			fileName, fileExt := match[pFileName], match[pFileExtension]

			if absPath, err := filepath.Abs(fileName); err == nil {
				fileName = absPath
			}

			file, exist := log.texFiles[fileName]
			if !exist {
				file = &File{
					LineNo:   1,
					FileName: fileName,
				}

				log.texFiles[fileName] = file
				log.fileExtensions.Increment(fileExt)
			}

			// Record where we were referenced from
			file.ImportedBy(log.CurrentFile)

			log.CurrentFile = file
			if *verbose {
				log.Printf("Entering %s", log.CurrentFile.FileName)
			}
		}

		return a.Do(ctx)
	}
}

func (log *LogFile) reportFiles(s util.ReportSection) {
	s.Headers("File", "Usage", "User", "Line")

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

		includes := make(util.Counter)
		m := make(map[string]*FileImporter)
		for _, user := range file.Includes {
			e := filepath.Base(user.File.FileName)
			includes.Increment(e)
			m[e] = user
		}

		v := strconv.Itoa(len(file.Includes))
		for _, e := range includes.Keys() {
			user := m[e]
			s.Append(k, v, e, strconv.Itoa(user.LineNo))
			k, v = "", ""
		}
	}
}
