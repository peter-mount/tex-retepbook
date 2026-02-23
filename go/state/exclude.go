package state

import (
	"context"
	"github.com/peter-mount/retep/go/util"
	task2 "github.com/peter-mount/retep/go/util/task"
	"strings"
)

// ExcludeFiles currently unused but allows us to exclude specific files
func ExcludeFiles(pat ...string) task2.Factory {
	return func(a task2.Task) task2.Task {

		for _, p := range pat {
			pStar, sStar := strings.HasPrefix(p, "*"), strings.HasSuffix(p, "*")
			p = strings.Trim(p, " *")
			switch {
			case pStar && sStar:
				a = a.Using(excludePath(strings.Contains, p))
			case pStar:
				a = a.Using(excludePath(strings.HasSuffix, p))
			case sStar:
				a = a.Using(excludePath(strings.HasPrefix, p))
			default:
				a = a.Using(excludePath(util.Equals, p))
			}
		}

		return a
	}
}

func excludePath(m func(string, string) bool, p string) task2.Factory {
	return func(a task2.Task) task2.Task {
		return func(ctx context.Context) error {
			state := GetState(ctx)
			if m(state.FileName, p) {
				return nil
			}
			return a.Do(ctx)
		}
	}
}
