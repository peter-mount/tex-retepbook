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
	fileName string    // fileName
	size     int       // Size on disk
	modTime  time.Time // last modified time
	dir      bool      // true if directory
	lines    int       // number of lines if we have read from it, 0 = unread
	fileType string    // type of file, "" if unknown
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

func (f *File) FileType() string {
	return f.fileType
}

// GetFile returns a *File, creating it if necessary
func (s *GlobalState) GetFile(fileName string) *File {
	fileName = util.StripCWD(fileName)
	return s.files.PutIfAbsent(fileName, newFile)
}

func newFile(fileName string) *File {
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

func (s *GlobalState) RefreshFile(fileName string) {
	fileName = util.StripCWD(fileName)
	s.files.Replace(fileName, func(_ string, file *File) *File {
		if file == nil {
			return newFile(fileName)
		} else {
			if fi, err := os.Stat(fileName); err == nil {
				file.size = int(fi.Size())
				file.modTime = fi.ModTime()
				file.dir = fi.IsDir()
			}
			return file
		}
	})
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

func (s *GlobalState) openFile(fileName string, f func(*File, io.Reader) error) error {
	fileInf := s.GetFile(fileName)
	if fileInf == nil {
		return os.ErrNotExist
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
	return f(fileInf, file)
}

func (s *GlobalState) OpenFile(fileName string, f func(io.Reader) error) error {
	return s.openFile(fileName, func(_ *File, r io.Reader) error {
		return f(r)
	})
}

func (s *GlobalState) OpenFileLines(fileName string, f func(int, string) error) error {
	return s.openFile(fileName, func(file *File, r io.Reader) error {
		lineNo := 0
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			lineNo++
			file.SetLines(lineNo)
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
