package parser

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
)

// ScanArgs factory which will run task against each file with a State
// object present
func ScanArgs(task Task) Task {
	return func(ctx context.Context) error {
		for _, fileName := range flag.Args() {
			var fi os.FileInfo
			fi, err := os.Stat(fileName)
			if err != nil {
				return err
			}

			if fi.IsDir() {
				return fmt.Errorf("%q is a directory", fileName)
			}

			state := NewState(fileName)
			err = task.Do(state.WithKey(ctx))
			if err != nil {
				return err
			}
		}

		return nil
	}
}

// FileScanner generates a Task that will be passed each line in a file
func FileScanner(task Task) Task {
	return func(ctx context.Context) error {
		state := GetState(ctx)

		f, err := os.Open(state.FileName)
		if err != nil {
			return err
		}
		defer f.Close()

		// reset the state
		state.LineNo = 0

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			state.LineNo++
			line := scanner.Text()
			subCtx := context.WithValue(ctx, "line", line)
			subCtx = context.WithValue(subCtx, "trimmed", strings.TrimSpace(line))
			err = task.Do(subCtx)
			if err != nil {
				return err
			}
		}
		return scanner.Err()
	}
}

func GetLine(ctx context.Context) string {
	return ctx.Value("line").(string)
}

func GetTrimmedLine(ctx context.Context) string {
	return ctx.Value("trimmed").(string)
}

/*
func ParseFile(ctx context.Context) error {
	state := GetState(ctx)
	index := GetIndex(ctx)

	f, err := os.Open(state.FileName)
	if err != nil {
		return err
	}
	defer f.Close()

	state.DocName = filepath.Join(index.BuildDir, state.PackageName+".tex")
	index.AddFile(state.DocName)

	fmt.Printf("Creating: %s\n", state.DocName)

	var w *Writer
	w, err = NewWriter(state.FileName, state.DocName)
	if err != nil {
		return err
	}
	defer w.Close()
	w.index = i

	w.Writef(`
%% Created at %s
%% Source file: %s
\chapter{%s}
\begin{widecontent}
`, time.Now().Format(time.RFC1123),
		baseFileName,
		packageName)
	defer func() {
		w.Writeln(`\end{widecontent}`)
	}()

	// \pkgIndex to include an index under the category of this packageName
	w.Writef("\\def\\pkgIndex#1{\\index{%s!#1}}\n", packageName)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		w.LineNo++
		if err = w.ParseLine(scanner.Text()); err != nil {
			return err
		}
	}
	return scanner.Err()
}
*/
