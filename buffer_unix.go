//go:build aix || linux || darwin || freebsd || openbsd || netbsd || dragonfly || solaris
// +build aix linux darwin freebsd openbsd netbsd dragonfly solaris

// Copyright 2013-2015 Bowery, Inc.

package prompt

import (
	"fmt"
)

// Refresh rewrites the prompt and buffer.
func (buf *Buffer) Refresh() error {
	if buf.Echo && buf.Cols <= 0 {
		return nil
	}
	prompt, err := buf.linePrompt()
	if err != nil {
		return err
	}

	// If we're not echoing just write prompt.
	if !buf.Echo {
		_, err := buf.Out.Write(mvLeftEdge)
		if err != nil {
			return err
		}

		_, err = buf.Out.Write([]byte(prompt))
		if err != nil {
			return err
		}

		_, err = buf.Out.Write(delRight)
		return err
	}

	prLen := len(prompt)
	start := 0
	size := buf.size
	pos := buf.pos

	// Get slice range that should be visible.
	for prLen+pos >= buf.Cols {
		start++
		size--
		pos--
	}
	for prLen+size > buf.Cols {
		size--
	}

	_, err = buf.Out.Write(mvLeftEdge)
	if err != nil {
		return err
	}

	_, err = buf.Out.Write([]byte(prompt))
	if err != nil {
		return err
	}

	_, err = buf.Out.Write(toBytes(buf.data[start : size+start]))
	if err != nil {
		return err
	}

	_, err = buf.Out.Write(delRight)
	if err != nil {
		return err
	}

	if pos+prLen == 0 {
		_, err = buf.Out.Write(mvLeftEdge)
		return err
	}
	_, err = buf.Out.Write([]byte(fmt.Sprintf(mvToCol, pos+prLen)))
	return err
}

// ClsScreen clears the screen and refreshes.
func (buf *Buffer) ClsScreen() error {
	buf.promptPrinted = false
	_, err := buf.Out.Write(clsScreen)
	if err != nil {
		return err
	}

	return buf.Refresh()
}
