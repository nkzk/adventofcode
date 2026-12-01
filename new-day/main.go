package main

import (
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type input struct {
	Year string
	Day  string
}

func main() {
	args := os.Args
	if len(os.Args) != 2 {
		log.Fatalf("Wrong args, supply <day> as command argument")
	}

	day := args[1]
	year := strconv.Itoa(time.Now().Year())

	err := generate("./templates", filepath.Join(year, day), &input{
		Year: year,
		Day:  day,
	})
	if err != nil {
		log.Fatalf("fialed to generate files: %v", err)
	}

}

func generate(src, dst string, data any) error {
	return filepath.WalkDir(src, func(
		path string,
		d fs.DirEntry,
		err error,
	) error {
		if err != nil {
			return err
		}

		if d.IsDir() || !strings.HasSuffix(path, ".tmpl") {
			return nil
		}

		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		target := filepath.Join(
			dst,
			strings.TrimSuffix(rel, ".tmpl"),
		)

		tmpl, err := template.New(filepath.Base(path)).
			Option("missingkey=error").
			ParseFiles(path)
		if err != nil {
			return err
		}

		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}

		file, err := os.Create(target)
		if err != nil {
			return err
		}
		defer file.Close()

		return tmpl.Execute(file, data)
	})
}
