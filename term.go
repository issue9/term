// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build aix || darwin || dragonfly || freebsd || hurd || linux || netbsd || openbsd || solaris || zos

package term

import "golang.org/x/sys/unix"

// Size 获取终端的尺寸
func Size(h int) (width, height int, err error) {
	size, err := unix.IoctlGetWinsize(h, unix.TIOCGWINSZ)
	if err != nil {
		return 0, 0, err
	}
	return int(size.Col), int(size.Row), nil
}

func IsTerminal(fd int) bool {
	_, err := unix.IoctlGetTermios(fd, ioctlGetTermios)
	return err == nil
}
