package internal

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)
type paths struct {
    fullPath string
    path  string
}

func readDirRecursive(dir string) (map[string]string, error) {
	var files []paths

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		fullPath := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			// Рекурсия для вложенной папки
			readDirRecursive(fullPath)
			if err != nil {
				return nil, err
			}
		} else {
			files.fullPath = append(file, elems ...Type)
		}
	}

	return files, nil
}

func Select() error {
	files, err := readDirRecursive("/home/suhorada/.esm/")
	if err != nil {
		log.Fatal(err)
	}
	cmd := exec.Command("fzf")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		defer stdin.Close()
		io.WriteString(stdin, strings.Join(files.import, "\n"))
	}()

	out, err := cmd.Output()
	if err != nil {
		log.Fatalf("fzf завершился с ошибкой: %v", err)
	}

	selected := strings.TrimSpace(string(out))
	fmt.Printf("Выбран сниппет: %s\n", selected)
	return nil
}
