package utils

import (
	"crypto/md5"
	"encoding/hex"
	"io"
	"os"
	"path"
	"strings"
)

func GetFileMD5(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := md5.New()
	_, _ = io.Copy(hash, file)
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func CreateDirIfNotExist(dirPath string) error {
	_, err := os.Stat(dirPath)
	if os.IsNotExist(err) {
		createErr := os.MkdirAll(dirPath, os.ModePerm)
		if createErr != nil {
			return createErr
		}
		return nil
	}
	return err
}

func ParseFileFullName(fullName string) (string, string) {
	extension := path.Ext(fullName)
	return strings.TrimSuffix(fullName, extension), extension
}
