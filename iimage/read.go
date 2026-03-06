package iimage

import (
	"os"
	"path"
)

func ReadImage(fileName string) (int, []byte) {
	var n       int
	var err     error
	var file    *os.File
	file, err = os.OpenFile(path.Join("public", fileName), os.O_RDONLY, 0444)
	if err != nil {
		return 0, nil
	}
	fileStat, err := file.Stat()
	if err != nil {
		return 0, nil
	}
	content := make([]byte, fileStat.Size())
	if n, err = file.Read(content); err != nil {
		return 0, nil
	}
	return n, content
}
