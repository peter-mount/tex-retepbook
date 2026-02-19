package debug

import (
	"context"
	"github.com/peter-mount/retep/go/util/regex"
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
	LogLineNo int
	FileName  string
	Includes  []*FileImporter
}

type FileImporter struct {
	File   *File // File including this file
	LineNo int   // Line number
}

func FileUsage(ctx context.Context) error {
	log := GetLogFile(ctx)

	if _, match := log.FindLast(fileNameRegexp); match != nil {
		fileName, fileExt := match[pFileName], match[pFileExtension]

		file, exist := log.texFiles[fileName]
		if !exist {
			file = &File{
				LogLineNo: log.lineNo,
				FileName:  fileName,
			}

			log.texFiles[fileName] = file
			log.FileExtensions.Increment(fileExt)
		}

		// Record where we were referenced from
		if log.CurrentFile != nil {
			file.Includes = append(file.Includes, &FileImporter{
				log.CurrentFile,
				log.lineNo,
			})
		}

		// Don't add to stack here, that's done in AddLogLine where ( ) have other uses
		// Set the new file
		log.CurrentFile = file
	}

	return nil
}
