package debug

import (
	"context"
	"flag"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
	"path/filepath"
	"sort"
	"strconv"
)

var (
	pDocumentClassName int
	pDocumentClassFile int
	documentClassRegex = regex.New().
		//
		Append(`\(`).Group(&pDocumentClassFile).Append(`[0-9a-zA-Z/_-]+`).Append(`.cls`).End().
		WhiteSpace().
		Append(`Document Class:`).WhiteSpace().
		Group(&pDocumentClassName).Append(`[^ \t]+`).End().
		Append(`.+`).
		EndOfLine().
		MustCompile()

	pPackageName int
	pPackageFile int
	packageRegex = regex.New().
		//
		Append(`\(`).Group(&pPackageFile).Append(`[0-9a-zA-Z/_-]+`).Append(`.sty`).End().
		Append(`Package:`).WhiteSpace().
		Group(&pPackageName).Append(`[^ \t]+`).End().
		Append(`.+`).
		EndOfLine().
		MustCompile()

	packageFlag = flag.Bool("packages", false, "Show packages")
)

func Packages(ctx context.Context) error {
	log := GetLogFile(ctx)

	startNo, match := log.FindLast(documentClassRegex)
	if startNo != LineNotFound {
		log.AddPackage("Document Class", match[pDocumentClassName], match[pDocumentClassFile])
		log.Clear()
		return task.StopTask
	}

	startNo, match = log.FindLast(packageRegex)
	if startNo != LineNotFound {
		log.AddPackage("Package", match[pPackageName], match[pPackageFile])
		log.Clear()
		return task.StopTask
	}

	return nil
}

func (log *LogFile) AddPackage(packageType, name, file string) {
	if _, exists := log.packages[name]; !exists {
		log.Counters.Increment(packageType)
	}
	log.packages[name] = append(log.packages[name], log.CurrentFile)
	if *packageFlag {
		log.Printf("%s %s %s", packageType, name, file)
	}
}

func (log *LogFile) reportPackages(s util.ReportSection) {
	s.Headers("Package", "Usage", "Package") //, "", "", "", "")

	if len(log.packages) == 0 {
		return
	}

	// l = sorted package names
	var l []string
	for k, c := range log.packages {
		if len(c) > 0 {
			l = append(l, k)
		}
	}
	sort.SliceStable(l, func(i, j int) bool {
		return l[i] < l[j]
	})

	for _, k := range l {
		l = nil
		lines := log.packages[k]
		numLines := len(lines)
		v := strconv.Itoa(numLines)
		for i, e := range lines {
			l = append(l, filepath.Base(e.FileName))
			if (i % 5) == 0 {
				s.Append(k, v, l...)
				l = nil
				k, v = "", ""
			}
		}

		if len(l) > 0 {
			s.Append(k, v, l...)
		}
	}
}
