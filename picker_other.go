//go:build !windows

package main

import "errors"

func pickFolder(title, start string) (string, error) {
	return "", errors.New(T("Hộp chọn thư mục chỉ có trên Windows"))
}
