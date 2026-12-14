// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

package term

import (
	"os"
	"strconv"

	"golang.org/x/sys/plan9"
)

// Size 获取终端的尺寸
//
// 直接读取 LINES 和 COLUMNS 环境变量来获取终端的尺寸。
func Size(h int) (width, height int, err error) {
	lines, err := strconv.Atoi(os.Getenv("LINES"))
	if err != nil {
		return 0, 0, err
	}

	cols, err := strconv.Atoi(os.Getenv("COLUMNS"))
	if err != nil {
		return 0, 0, err
	}

	return cols, lines, nil
}

func IsTerminal(fd int) bool {
	path, err := plan9.Fd2path(fd)
	return err == nil && (path == "/dev/cons" || path == "/mnt/term/dev/cons")
}
