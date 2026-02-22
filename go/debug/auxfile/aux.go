package auxfile

import (
	"bufio"
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/cmd"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"os"
	"strconv"
)

const (
	auxKey = "AuxFile"
)

// Aux represents the .auxfile file
type Aux struct {
	fileName string
	lineNo   int
	line     string
	Labels   util.StringMap[util.List[*Label]]
	Toc      util.StringMap[util.List[*TocEntry]]
}

func (a *Aux) FileName() string {
	return a.fileName
}

func (a *Aux) LineRef(i int) string {
	return util.Join(":", a.fileName, strconv.Itoa(i))
}

func (a *Aux) LineNo() int {
	return a.lineNo
}

func (a *Aux) Line() string {
	return a.line
}

func (a *Aux) setLine(s string) {
	a.lineNo++
	a.line = s
}

func GetAux(ctx context.Context) *Aux {
	if a, ok := ctx.Value(auxKey).(*Aux); ok {
		return a
	}
	return nil
}

func ScanAuxFile(nextTask task.Task) task.Task {
	return func(ctx context.Context) error {
		state := state2.GetState(ctx)

		aux := &Aux{fileName: util.ReplaceExt(state.FileName, ".aux")}

		return task.Of().
			// Tasks to scan aux file
			Then(newlabel).
			Then(newToc).
			Using(aux.scanAux).
			// One all done then proceed to the original task
			Then(nextTask).
			Do(context.WithValue(ctx, auxKey, aux))
	}
}

func (a *Aux) Printf(f string, args ...any) {
	fmt.Printf("%05d ", a.lineNo)
	fmt.Printf(f, args...)
	fmt.Println()
}

func (a *Aux) scanAux(task2 task.Task) task.Task {
	return func(ctx context.Context) error {
		if cmd.IsVerbose() {
			a.Printf("Opening %s", a.fileName)
		}
		f, err := os.Open(a.fileName)
		if err != nil {
			return err
		}
		defer func() {
			if cmd.IsVerbose() {
				a.Printf("Closed %s", a.fileName)
			}
			f.Close()
		}()

		a.lineNo = 0

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			a.setLine(scanner.Text())
			err = task2.Do(ctx)
			if err != nil {
				return err
			}
		}
		return scanner.Err()
	}
}
