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

	startNo, match := log.FindLast(packageRegex)
	if startNo != LineNotFound {
		log.AddPackage(match[pPackageType], match[pPackageName])
		log.Clear()
		return task.StopTask
	}

	return nil
}

func (log *LogFile) AddPackage(packageType, name string) {
	// Count distinct entries
	if _, exists := log.packages[name]; !exists {
		log.counters.Increment(packageType)
	}

	// All under packages
	log.packages[name] = append(log.packages[name], log.CurrentFile)
	if *packageFlag {
		log.Printf("%s: %s %s", packageType, name, log.CurrentFile.FileName)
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
		if SkipFile(k) {
			continue
		}

		l = nil
		lines := log.packages[k]
		numLines := len(lines)
		v := strconv.Itoa(numLines)
		i := 0
		l = append(l, v)
		for _, e := range lines {
			if SkipFile(e.FileName) {
				continue
			}

			l = append(l, filepath.Base(e.FileName))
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
	}
}
