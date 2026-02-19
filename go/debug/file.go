package debug

import (
	"context"
	"github.com/peter-mount/retep/go/util/regex"
	"os"
	"path/filepath"
	"strings"
)

var (
	pFileName      int
	pFileExtension int
	fileNameRegexp = regex.New().
		//
		Append(`\(`).
		Group(&pFileName).
		Group(nil).Append(`\.?/`).End().
		Append(`[-0-9a-zA-Z/_\.]+`).
		Group(&pFileExtension).Append(`\.`).Append(`[-0-9a-z/_]+`).End().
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

func (f *File) GetPackageName() string {
	p, _ := filepath.Abs(f.FileName)

	if pwd, err := os.Getwd(); err == nil {
		if strings.HasPrefix(p, pwd) {
			return p[len(pwd):]
		}
	}

	return p
}

func FileUsage(ctx context.Context) error {
	log := GetLogFile(ctx)

	if _, match := log.FindLast(fileNameRegexp); match != nil {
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
			log.FileExtensions.Increment(fileExt)
		}

		// Record where we were referenced from
		if log.CurrentFile != nil {
			file.Includes = append(file.Includes, &FileImporter{
				log.CurrentFile,
				log.GetLineNo(),
			})
		}

		// Don't add to stack here, that's done in AddLogLine where ( ) have other uses
		// Set the new file
		log.CurrentFile = file
	}

	return nil
}
