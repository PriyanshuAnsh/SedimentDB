package main

import (
	"fmt"
	"math/rand/v2"
	"os"
)

func SaveDataFile1(path string, data []byte) error {
	flags := os.O_CREATE | os.O_TRUNC | os.O_WRONLY
	fp, err := os.OpenFile(path, flags, 0644)
	if err != nil {
		return err
	}
	defer fp.Close()
	_, err = fp.Write(data)
	if err != nil {
		return err
	}
	return fp.Sync()
}

func SaveDataFile2(path string, data []byte) error {
	tmp := fmt.Sprintf("%s.tmp.%d", path, rand.Int())

	flags := os.O_CREATE | os.O_TRUNC | os.O_WRONLY
	fp, err := os.OpenFile(tmp, flags, 0644)
	if err != nil {
		return err
	}
	defer func() {
		err := fp.Close()
		if err != nil {
			os.Remove(tmp)
		}
	}()
	_, err = fp.Write(data)
	if err != nil {
		return err
	}
	err = fp.Sync()
	if err != nil {
		return nil
	}

	return os.Rename(tmp, path)
}

func main() {

}
