package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"sort"
)

type By func(f1, f2 *fs.FileInfo) bool

func (by By) Sort(files []fs.FileInfo) {
	f := &fileSorter{
		files: files,
		by:    by, // The Sort method's receiver is the function (closure) that defines the sort order.
	}
	sort.Sort(f)
}

func sortByName(f1, f2 *fs.FileInfo) bool {
	return (*f1).Name() < (*f2).Name()
}

type fileSorter struct {
	files []fs.FileInfo
	by    func(p1, p2 *fs.FileInfo) bool // Closure used in the Less method.
}

func (s *fileSorter) Len() int {
	return len(s.files)
}

func (s *fileSorter) Swap(i, j int) {
	s.files[i], s.files[j] = s.files[j], s.files[i]
}

func (s *fileSorter) Less(i, j int) bool {
	return s.by(&s.files[i], &s.files[j])
}

func printTree(path string, printFiles bool, output io.Writer, strGraf string) error {

	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("ошибка при открытии файла: %v", err)
	}

	allDir, err := file.Readdir(0)
	if err != nil {
		return fmt.Errorf("ошибка при чтении директории: %v", err)
	}

	newAllDir := make([]fs.FileInfo, len(allDir))
	if !printFiles {
		ind := 0
		for _, val := range allDir {
			if val.IsDir() {
				newAllDir[ind] = val
				ind++
			}
		}
		allDir = newAllDir[:ind]
	}

	By(sortByName).Sort(allDir)

	var strGrafPrint, strGrafLevel string = strGraf, strGraf
	for i, val := range allDir {
		if i == len(allDir)-1 {
			strGrafPrint = strGraf + "└───"
			strGrafLevel = strGraf + "	"
		} else {
			strGrafPrint = strGraf + "├───"
			strGrafLevel = strGraf + "│	"
		}

		if val.IsDir() {
			fmt.Fprintf(output, "%v\n", strGrafPrint+val.Name())
			if res := printTree(path+"\\"+val.Name(), printFiles, output, strGrafLevel); res != nil {
				return fmt.Errorf("ошибка при чтении директории: %v", err)
			}
		} else if printFiles {
			if val.Size() == 0 {
				fmt.Fprintf(output, "%v (empty)\n", strGrafPrint+val.Name())
			} else {
				fmt.Fprintf(output, "%v (%vb)\n", strGrafPrint+val.Name(), val.Size())
			}
		}
	}
	return nil
}

func dirTree(output io.Writer, path string, printFiles bool) error {
	var strGraf string
	err := printTree(path, printFiles, output, strGraf)
	return err
}

func main() {
	out := os.Stdout
	if !(len(os.Args) == 2 || len(os.Args) == 3) {
		panic("usage go run main.go . [-f]")
	}
	path := os.Args[1]
	// fmt.Printf("Аргументы строки %v", os.Args[1])
	printFiles := len(os.Args) == 3 && os.Args[2] == "-f"
	// buffer := new(bytes.Buffer)
	err := dirTree(out, path, printFiles)
	if err != nil {
		panic(err.Error())
	}

}
