package state

import (
	"context"
	"crypto/md5"
	"encoding/base32"
	"fmt"
	"github.com/peter-mount/retep/go/cmd"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"path/filepath"
	"strings"
	"time"
)

type GlobalState struct {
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

func NewGlobalState(buildDir, distDir string) task.Factory {
	return func(task task.Task) task.Task {
		return func(ctx context.Context) error {
			i := &GlobalState{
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

func (i *GlobalState) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, "GlobalState", i)
}

func GetIndex(ctx context.Context) *GlobalState {
	return ctx.Value("GlobalState").(*GlobalState)
}

func (i *GlobalState) Close() {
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

func (i *GlobalState) AddDef(f ...string) *GlobalState {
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

func (i *GlobalState) AddFile(f string) {
	// Ensure we include the file only once.
	// the filepath.Abs() ensures we are unique even if someone tries different paths to the same file
	k, err := filepath.Abs(f)
	if err != nil {
		panic(fmt.Errorf("during GlobalState.AddFile: %v", err))
	}

	if _, exist := i.fileMap[k]; !exist {
		i.fileMap[k] = f
		i.files = append(i.files, f)
	}
}

func (i *GlobalState) DefineMacro(k string) *GlobalState {
	k = strings.TrimPrefix(k, `\`)
	i.macros[k] = true
	return i
}

func (i *GlobalState) IsMacroDefined(k string) bool {
	k = strings.TrimPrefix(k, `\`)
	_, exists := i.macros[k]
	return exists
}
