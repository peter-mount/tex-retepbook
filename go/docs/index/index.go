package index

import (
	"context"
	"crypto/md5"
	"encoding/base32"
	"fmt"
	"github.com/peter-mount/retep/go/cmd"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"path/filepath"
	"strings"
	"time"
)

type Index struct {
	DestName string                 // File name of index
	BuildDir string                 // directory containing index and generated files
	DistDir  string                 //Directory to contain compiled files
	w        *util.Writer           // Writer for index file
	defs     []string               // definitions to place in index file
	defMap   map[string]bool        // map used to ensure defs is unique
	files    []string               // files for  LaTeX to input from the index
	fileMap  map[string]string      // map used to ensure files is unique
	macros   map[string]interface{} // map of macros defined by us in every project
}

func NewIndex(buildDir, distDir string) task.Factory {
	return func(task task.Task) task.Task {
		return func(ctx context.Context) error {
			i := &Index{
				DestName: filepath.Join(buildDir, "content.tex"),
				BuildDir: buildDir,
				DistDir:  distDir,
				defMap:   make(map[string]bool),
				fileMap:  make(map[string]string),
				macros:   make(map[string]interface{}),
			}

			if cmd.IsVerbose() {
				fmt.Printf("Creating %s\n", i.DestName)
			}
			w, err := util.NewWriter(i.DestName)
			if err != nil {
				return err
			}
			i.w = w
			defer i.Close()

			i.w.Comment("Created at %s", time.Now().Format(time.RFC1123))

			return task.Do(i.WithKey(ctx))
		}
	}
}

func (i *Index) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, "Index", i)
}

func GetIndex(ctx context.Context) *Index {
	return ctx.Value("Index").(*Index)
}

func (i *Index) Close() {
	if i.w == nil {
		return
	}

	for _, l := range i.defs {
		i.w.Writeln(l)
	}

	i.w.Writeln("%")

	for _, l := range i.files {
		i.w.Writef("\\input{%s}\n", l)
	}

	i.w.Close()
	i.w = nil

	if cmd.IsVerbose() {
		fmt.Printf("Closed %s\n", i.DestName)
	}
}

func (i *Index) AddDef(f ...string) *Index {
	// Check we are unique
	hash := base32.HexEncoding.EncodeToString(
		md5.New().Sum(
			[]byte(strings.Join(f, ""))))

	if _, exist := i.defMap[hash]; !exist {
		i.defMap[hash] = true
		i.defs = append(i.defs, f...)
	}
	return i
}

func (i *Index) AddFile(f string) {
	// Ensure we include the file only once.
	// the filepath.Abs() ensures we are unique even if someone tries different paths to the same file
	k, err := filepath.Abs(f)
	if err != nil {
		panic(fmt.Errorf("during Index.AddFile: %v", err))
	}

	if _, exist := i.fileMap[k]; !exist {
		i.fileMap[k] = f
		i.files = append(i.files, f)
	}
}

func DefineMacroTask(ctx context.Context) error {
	state := state2.GetState(ctx)
	GetIndex(ctx).
		AddDef("% From " + state.FileName).
		AddDef(state.TrimmedLine[len(util.DefineMacro):])
	return nil
}

func (i *Index) DefineMacro(k string) *Index {
	k = strings.TrimPrefix(k, `\`)
	i.macros[k] = true
	return i
}

func (i *Index) IsMacroDefined(k string) bool {
	k = strings.TrimPrefix(k, `\`)
	_, exists := i.macros[k]
	return exists
}
