package debug

import (
	"context"
	"flag"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/report"
	"github.com/peter-mount/retep/go/util/task"
	"path/filepath"
	"strconv"
)

var (
	pPackageType int
	pPackageName int
	packageRegex = regex.New().
		//
		OneOf(&pPackageType, `Package`, `Document Class`).Append(`:`).WhiteSpace().
		Group(&pPackageName).Append(`[^ \t]+`).End().
		MustCompile()

	packageFlag = flag.Bool("packages", false, "Show packages")
)

func Packages(ctx context.Context) error {
	log := GetLogFile(ctx)
	buf := log.LineBuffer

	if startNo, match := buf.FindLast(packageRegex); startNo != util.LineNotFound {
		log.AddPackage(match[pPackageType], match[pPackageName])
		buf.Clear()
		return task.StopTask
	}

	return nil
}

func (log *LogFile) AddPackage(packageType, name string) {
	// Count distinct entries
	if log.packages.ContainsKey(name) {
		log.stats.Increment(packageType)
	}

	// All under packages
	log.packages.Replace(name, func(_ string, files []*File) []*File {
		return append(files, log.CurrentFile)
	})

	if *packageFlag {
		log.Printf("%s: %s %s", packageType, name, log.CurrentFile.FileName())
	}
}

func (log *LogFile) reportPackages(s report.ReportSection) {
	s.Headers("Package", "Usage", "Package")

	if log.packages.IsEmpty() {
		return
	}

	_ = log.packages.ForEachSortedInsensitiveKey(func(k string, lines []*File) error {
		if SkipFile(k) {
			return nil
		}

		var l []string
		numLines := len(lines)
		v := strconv.Itoa(numLines)
		i := 0
		l = append(l, v)
		for _, e := range lines {
			if SkipFile(e.FileName()) {
				continue
			}

			l = append(l, filepath.Base(e.FileName()))
			i++
			if (i % 5) == 0 {
				s.Append(k, l...)
				l = nil
				k = ""
				l = append(l, "")
			}
		}

		if len(l) > 0 {
			s.Append(k, l...)
		}

		return nil
	})
}
