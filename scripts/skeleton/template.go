// Package skeleton
// https://github.com/alexchao26/advent-of-code-go/blob/main/scripts/skeleton/skeleton.go
package skeleton

import (
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"text/template"
)

//go:embed template/*.go
var fs embed.FS


func Run(day, year int) {
	if day > 25 || day <= 0 {
		log.Fatalf("invalid day value, must be 1 through 25, got %v", day)
	}

	if year < 2015 {
		log.Fatalf("invalid year, no advent of code before 2015,got %v", year)
	}

	ts, err := template.ParseFS(fs, "template/*.go")
	if err != nil {
		log.Fatalf("parsing template directory: %s", err)
	}

	pwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("getting working directory: %v", err)
	}
	
	mainFilepath := filepath.Join(pwd,fmt.Sprintf("%d/day%02d/main.go", year, day))
	testFilepath := filepath.Join(pwd,fmt.Sprintf("%d/day%02d/main_test.go", year, day))

	if err = os.MkdirAll(filepath.Dir(mainFilepath), os.ModePerm); err != nil {
		log.Fatalf("creating director: %v", err)
	}
	
	// Make sure not to overwrite existing files
	_, err = os.Stat(mainFilepath)
	if err == nil {
		log.Fatalf("main file already exists: %s", mainFilepath)
	}
	
	_, err = os.Stat(testFilepath)
	if err == nil {
		log.Fatalf("main file already exists: %s", testFilepath)
	}

	// Create files
	mainFile, err := os.Create(mainFilepath)
	if err != nil {
		log.Fatalf("creating main file: %v", err)
	}

	testFile, err := os.Create(testFilepath)
	if err != nil {
		log.Fatalf("creating test file: %v", err)
	}

	ts.ExecuteTemplate(mainFile, "main.go", nil)
	ts.ExecuteTemplate(testFile, "main_test.go", nil)

	log.Printf("templates made for %d-day%d\n", year, day)
	


}
