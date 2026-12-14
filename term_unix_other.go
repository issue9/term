// SPDX-FileCopyrightText: 2026 caixw
//
// SPDX-License-Identifier: MIT

//go:build aix || hurd || linux || solaris || zos

package term

import "golang.org/x/sys/unix"

const ioctlGetTermios = unix.TCGETS
