package state

import (
	"bufio"
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"github.com/spf13/cobra"
	"io"
	"os"
	"time"
)

type GlobalState struct {
	files util.StringMap[*File]
	cmd   *cobra.Command
	args  util.List[string]
}

func NewGlobalState(a task.Task) task.Task {
	return func(ctx context.Context) error {
		global := &GlobalState{
			cmd:  task.GetCommand(ctx),
			args: task.GetCommandArgs(ctx),
		}

		defer global.Close()

		return a.Do(global.WithKey(ctx))
	}
}

func (s *GlobalState) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, "GlobalState", s)
}

func GetGlobalState(ctx context.Context) *GlobalState {
	return ctx.Value("GlobalState").(*GlobalState)
}

func (s *GlobalState) Close() {
}

func (s *GlobalState) GetCommand() *cobra.Command {
	return s.cmd
}

func (s *GlobalState) ForEachArg(f func(string) error) error {
	return s.args.ForEach(f)
}

type File struct {
	fileName string
	size     int
	modTime  time.Time
	lines    int
	dir      bool
}

func (f *File) Size() int {
	return f.size
}

func (f *File) ModTime() time.Time {
	return f.modTime
}

func (f *File) IsDir() bool {
	return f.dir
}

func (f *File) FileName() string {
	return f.fileName
}

func (f *File) Lines() int {
	return f.lines
}

func (f *File) SetLines(lines int) {
	f.lines = lines
}

// GetFile returns a *File, creating it if necessary
func (s *GlobalState) GetFile(fileName string) *File {
	return s.files.PutIfAbsent(util.StripCWD(fileName), newFile)
}

func newFile(fileName string) *File {
	fileName = util.StripCWD(fileName)

	if fi, err := os.Stat(fileName); err == nil {
		return &File{
			fileName: fileName,
			size:     int(fi.Size()),
			modTime:  fi.ModTime(),
			dir:      fi.IsDir(),
		}
	}
	return nil
}

func (s *GlobalState) CreateFile(fileName string, f func(io.Writer) error) error {
	fileInf := s.GetFile(fileName)
	if fileInf == nil {
		return fmt.Errorf("no File for %s", fileName)
	}

	if util.IsVerbose() {
		fmt.Printf("Creating %s\n", fileName)
	}
	file, err := os.OpenFile(fileInf.FileName(), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		return err
	}
	defer func() {
		file.Close()
		if util.IsVerbose() {
			fmt.Printf("Closed %s\n", fileName)
		}
	}()
	return f(file)
}

func (s *GlobalState) OpenFile(fileName string, f func(io.Reader) error) error {
	fileInf := s.GetFile(fileName)
	if fileInf == nil {
		return fmt.Errorf("no File for %s", fileName)
	}

	if util.IsVerbose() {
		fmt.Printf("Opening %s\n", fileName)
	}
	file, err := os.Open(fileInf.FileName())
	if err != nil {
		return err
	}
	defer func() {
		file.Close()
		if util.IsVerbose() {
			fmt.Printf("Closed %s\n", fileName)
		}
	}()
	return f(file)
}

func (s *GlobalState) OpenFileLines(fileName string, f func(int, string) error) error {
	return s.OpenFile(fileName, func(r io.Reader) error {
		lineNo := 0
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			lineNo++
			if err := f(lineNo, scanner.Text()); err != nil {
				return err
			}
		}
		return scanner.Err()
	})
}

func (s *GlobalState) GetFiles() []*File {
	var r []*File
	_ = s.files.ForEachSortedInsensitiveKey(func(_ string, file *File) error {
		if !file.IsDir() {
			r = append(r, file)
		}
		return nil
	})
	return r
}
