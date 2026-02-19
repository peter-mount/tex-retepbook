package debug

import (
	"context"
	"flag"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
	"path/filepath"
)

var (
	pNestType int
	pFileName int
	nestRegex = regex.New().
		//
		OneOf(&pNestType, "(", ")").
		OptionalGroup(&pFileName).
		Append(`\.?/`).
		Append(`[-0-9a-zA-Z/_\.]+`).
		End(). // filename group
		MustCompile()

	verbose = flag.Bool("v", false, "Verbose")
)

// AddLogLine adds the current line to LogFile, handling joining wrapped lines
func AddLogLine(a task.Task) task.Task {
	return func(ctx context.Context) error {
		state := state2.GetState(ctx)
		line := state.RawLine

		log := GetLogFile(ctx)

		// Count line number
		log.logLineCount++

		// If concatNext is true then we append it to the last line in the buffer.
		// This unwraps the log file
		if log.concatNext {
			l := len(log.lines) - 1
			log.lines[l] = log.lines[l] + line
		} else {
			// Not set then append to the buffer as a new line
			log.lines = append(log.lines, state.RawLine)

			// Keep last LogBufferSize lines in memory
			for len(log.lines) > LogBufferSize {
				log.lines = log.lines[1:]
			}
		}

		// Now set concatNext if the current line was wrapped and if so then we wait for the next one
		log.concatNext = len(line) >= 79
		if log.concatNext {
			return nil
		}

		return a.Do(ctx)
	}
}

// LogContext Handle ( ) nesting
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
