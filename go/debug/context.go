package debug

import (
	"context"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"path/filepath"
)

// LogContext Handle ( ) nesting and detecting which file the log is referencing to.
// The latter is done where the block starts with a file name.
// e.g. (./mylocalfile.tex), (test.mw) or )(/path/xfor.sty
// The last one ends one file then starts another longer block
func LogContext(a task.Task) task.Task {
	return func(ctx context.Context) error {
		log := GetLogFile(ctx)
		for _, match := range nestRegex.FindAllStringSubmatch(log.CurrentLine(), -1) {
			switch match[pNestType] {
			case "(":
				log.enterFile(match[pFileName])

			case ")":
				log.exitFile()
			}
		}

		return a.Do(ctx)
	}
}

func (log *LogFile) enterFile(fileName string) {

	// No match so record nil so ")" doesn't change anything
	if fileName == "" {
		log.fileStack = append(log.fileStack, nil)
		return
	}

	fileExt := filepath.Ext(fileName)

	// Relative paths will be from where the log file is located not the cwd
	if !filepath.IsAbs(fileName) {
		fileName = filepath.Join(log.BaseDir, fileName)
	}

	if absPath, err := filepath.Abs(fileName); err == nil {
		fileName = absPath
	}

	file, exist := log.texFiles[fileName]
	if !exist {
		file = &File{FileName: fileName}

		log.texFiles[fileName] = file
		log.fileExtensions.Increment(fileExt)
	}

	old := log.CurrentFile
	log.CurrentFile = file
	if old != file {
		// Record the old file so ")" reverts back to it
		log.fileStack = append(log.fileStack, old)

		// Include the new file in old's import list
		old.Imports(log.CurrentFile)

		if *verbose {
			log.Printf("Entering %s", util.StripCWD(log.CurrentFile.FileName))
		}
	} else {
		// Record nil so ")" doesn't change the current file
		log.fileStack = append(log.fileStack, nil)
	}

}

func (log *LogFile) exitFile() {
	if len(log.fileStack) == 0 {
		panic(log.Errorf("Empty File stack: %v", log.CurrentLine()))
	}

	old := log.CurrentFile

	l := len(log.fileStack) - 1
	nextFile := log.fileStack[l]
	log.fileStack = log.fileStack[:l]

	if nextFile != nil || len(log.fileStack) == 0 {
		log.CurrentFile = nextFile
	}

	if *verbose && old != nil && old != log.CurrentFile {
		log.Printf("Exiting %s", util.StripCWD(old.FileName))
	}
}
