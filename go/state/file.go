package state

import (
	"bufio"
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

var (
	fileTypes map[string]string
)

const (
	// TocFileType ToC's use file type to define the type not like index which uses the file name
	TocFileType = "ToC"
)

func init() {
	fileTypes = map[string]string{
		".aux": "Aux",
		// Biber BibLaTeX
		".bbl": "Biber Aux",
		".bcf": "Biber Cgf",
		".blg": "Biber Log",
		//
		".glo": "Glossary",
		//
		".html": "HTML",
		//
		".idx": "Index",
		".ilg": "makeindex",
		".log": "Log",
		// Nomencl
		".nlo": "Nomencl",
		".nls": "Nomencl",
		//
		".pdf": "PDF",
		".tex": "TeX",
		//
		".toc": TocFileType,
		//
		".xdy": "xindy style",
	}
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
	if f == nil {
		return 0
	}
	return f.size
}

func (f *File) ModTime() time.Time {
	if f == nil {
		return time.Time{}
	}
	return f.modTime
}

func (f *File) IsDir() bool {
	if f == nil {
		return false
	}
	return f.dir
}

func (f *File) FileName() string {
	if f == nil {
		return ""
	}
	return f.fileName
}

func (f *File) Lines() int {
	if f == nil {
		return 0
	}
	return f.lines
}

func (f *File) SetLines(lines int) {
	if f != nil {
		f.lines = lines
	}
}

func (f *File) FileType() string {
	if f == nil {
		return ""
	}
	return f.fileType
}

func (f *File) SetFileType(fileType string) {
	if f != nil && f.fileType == "" {
		f.fileType = fileType
	}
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
			fileType: fileTypes[filepath.Ext(fileName)],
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
	fileName = util.AbsPath(fileName)

	if util.IsVerbose() {
		fmt.Printf("Creating %s\n", fileName)
	}
	file, err := os.OpenFile(fileName, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		return err
	}
	defer func() {
		file.Close()
		if util.IsVerbose() {
			fmt.Printf("Closed %s\n", fileName)
		}
		// Refresh the file details
		s.RefreshFile(fileName)
	}()

	// Ensure we have the file details cached
	s.RefreshFile(fileName)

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
		fmt.Printf("Open failed: %s\n", fileInf.FileName())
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

func (s *GlobalState) GetFiles(p dataset.DataRowConsumer) {
	_ = s.files.ForEachSortedInsensitiveKey(func(_ string, file *File) error {
		if !file.IsDir() {
			p(file.FileName(),
				strconv.Itoa(file.Lines()),
				strconv.Itoa(file.Size()),
				file.ModTime().Format("2006-01-02 15:04:05 Z07:00"),
				file.FileType())
		}
		return nil
	})
}
