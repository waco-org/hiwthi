package main

import (
	"bytes"
	"io"
)

// quietWriter passes on a program's output unless all it says is that
// nothing needed doing, as mise install and uv do on every apply. Lines
// saying so are held back; the first other line releases them, and what
// follows goes straight through. Call finish when the program ends: held
// lines are dropped if it succeeded, written if it failed. Output it doesn't
// recognize is passed on, so a change in the tools' wording makes Hiwthi
// noisier, never silent.
type quietWriter struct {
	out     io.Writer
	held    []byte // whole lines saying nothing was done
	partial []byte // a line not yet ended
	open    bool   // a line saying something else came: pass everything
}

// idlePhrases mark the lines of mise and uv that report nothing done.
var idlePhrases = [][]byte{
	[]byte("already installed"),       // mise per tool and summary, uv python and tool
	[]byte("all tools are installed"), // mise
}

// idle tells whether a line only says that nothing needed doing.
func idle(line []byte) bool {
	line = bytes.TrimSpace(line)
	if len(line) == 0 || bytes.HasPrefix(line, []byte("mise by @jdx")) { // mise's banner
		return true
	}
	for _, p := range idlePhrases {
		if bytes.Contains(line, p) {
			return true
		}
	}
	return false
}

func (w *quietWriter) Write(p []byte) (int, error) {
	if w.open {
		return w.out.Write(p)
	}
	w.partial = append(w.partial, p...)
	for {
		i := bytes.IndexByte(w.partial, '\n')
		if i < 0 {
			break
		}
		if !idle(w.partial[:i+1]) {
			w.open = true
			if err := w.release(); err != nil {
				return 0, err
			}
			break
		}
		w.held = append(w.held, w.partial[:i+1]...)
		w.partial = w.partial[i+1:]
	}
	return len(p), nil
}

// release writes what is held back and the unfinished line.
func (w *quietWriter) release() error {
	_, err := w.out.Write(append(w.held, w.partial...))
	w.held, w.partial = nil, nil
	return err
}

// finish ends the program's output: ok tells whether it succeeded.
func (w *quietWriter) finish(ok bool) error {
	if w.open || (ok && idle(w.partial)) {
		w.held, w.partial = nil, nil
		return nil
	}
	return w.release()
}
