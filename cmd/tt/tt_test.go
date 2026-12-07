package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/tox2ik/ttrack/glue"
	. "github.com/tox2ik/ttrack/model"
)

var ow io.Writer = bytes.NewBuffer(nil)

func TestMain(m *testing.M) {
	// never open the TUI from a test, even when go test runs in a terminal
	canAsk = func() bool { return false }
	glue.WipeTestFiles()
	code := m.Run()
	glue.WipeTestFiles()
	os.Exit(code)
}


func TestCount(t *testing.T) {
	args := Arguments{
		DoCount: true,
		OutPath: filepath.Join(t.TempDir(), "tt-should-be-empty"), // resolved automatically if not specified
	}

	_ = mainAct(args, ow)

	s, err := os.Stat(args.OutPath)

	if err != nil {
		fmt.Println(err)
	}
	assert.Equal(t, 0, int(s.Size()))
}
