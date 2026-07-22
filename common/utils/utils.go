package utils

import (
	"context"
	"encoding/json"
	"errors"
	"io/ioutil"
	"os"
	"strconv"
	"time"

	"github.com/shirou/gopsutil/process"
)

// 是不是正常的文件
func IsRegularFile(path string) bool {
	fi, err := os.Stat(path)
	if err != nil {
		return false
	}
	return fi.Mode().IsRegular()
}

func IsDir(path string) bool {
	fi, err := os.Stat(path)
	if err != nil {
		return false
	}
	return fi.Mode().IsDir()
}

// 文件或目录是否存在
func IsFileExist(path string) bool {
	if _, err := os.Stat(path); err != nil {
		return false
	}
	return true
}

// 写json结构体到文件
func WriteJsonFile(filename string, v interface{}) error {
	if v == nil {
		return errors.New("invalid value")
	}

	f, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func ReadJsonFile(filename string, v interface{}) error {
	if v == nil {
		return errors.New("invalid value")
	}

	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func WriteIntFile(filename string, n int) error {
	b := []byte(strconv.Itoa(n))
	return ioutil.WriteFile(filename, b, 0600)
}

func ReadIntFile(filename string) (int, error) {
	b, err := ioutil.ReadFile(filename)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(string(b))
}

func WaitForPidToExit(ctx context.Context, queryInterval time.Duration, pid int32) error {
	ticker := time.NewTicker(queryInterval)
	defer ticker.Stop()
	for range ticker.C {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			pidExists, err := process.PidExistsWithContext(ctx, pid)
			if err != nil {
				return err
			}

			if !pidExists {
				return nil
			}
		}
	}

	panic("unreachable code in WaitForPidToExit")
}
