// Package compiler runs React Compiler on JavaScript and TypeScript source.
//
// The compiler is babel-plugin-react-compiler with Babel, converted to Go
// in internal/engine. No JavaScript engine is involved. It is a module of its
// own, so that programs that only use goreact do not download it.
package compiler

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"unicode/utf16"

	"unicode/utf8"

	"github.com/rin2yh/goreact/compiler/internal/engine"
	"github.com/rin2yh/goreact/compiler/internal/engine/base"
)

const memory = 1536 << 20

// Options are the options of babel-plugin-react-compiler, such as
// compilationMode, target and panicThreshold. They are passed as JSON.
type Options map[string]any

// Error is an error thrown by Babel or by React Compiler, such as a syntax
// error. Message is the text of the JavaScript error.
type Error struct{ Message string }

func (e *Error) Error() string { return e.Message }

// Compiler is one instance of React Compiler. Its methods may be called from
// several goroutines, and run one at a time.
type Compiler struct {
	mu sync.Mutex
	m  *base.Module
}

// New returns a Compiler. The instance starts on the first call to Compile.
func New() *Compiler { return &Compiler{} }

// Compile compiles the source of one module and returns the generated code.
// A file name ending in .ts is read as TypeScript, one ending in .tsx as
// TypeScript with JSX, and any other as JavaScript with JSX and Flow.
func (c *Compiler) Compile(filename, source string, options Options) (code string, err error) {
	if options == nil {
		options = Options{}
	}
	encoded, err := json.Marshal(options)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	defer func() {
		if r := recover(); r != nil {
			c.release()
			code, err = "", fmt.Errorf("compiler: stopped: %v", r)
		}
	}()
	if c.m == nil {
		c.m = engine.NewWithWASIReserve(base.NewWASI(base.WASIConfig{Stdout: io.Discard, Stderr: io.Discard}), memory)
		engine.Initialize(c.m)
		engine.Init(c.m)
	}
	parts := [][]uint16{utf16.Encode([]rune(filename)), utf16.Encode([]rune(source)), utf16.Encode([]rune(string(encoded)))}
	at := uint32(engine.Input(c.m, int32(len(parts[0])+len(parts[1])+len(parts[2]))))
	for _, part := range parts {
		for _, unit := range part {
			binary.LittleEndian.PutUint16(c.m.Memory[at:], unit)
			at += 2
		}
	}
	result := c.m.Memory[uint32(engine.Compile(c.m, int32(len(parts[0])), int32(len(parts[1])), int32(len(parts[2])))):]
	text, n := binary.LittleEndian.Uint32(result), binary.LittleEndian.Uint32(result[4:])
	if binary.LittleEndian.Uint32(result[8:]) != 0 {
		units := make([]uint16, n)
		for i := range units {
			units[i] = binary.LittleEndian.Uint16(c.m.Memory[text+uint32(i)*2:])
		}
		code = string(utf16.Decode(units))
	} else {
		bytes := make([]byte, 0, n)
		for _, b := range c.m.Memory[text:][:n] {
			bytes = utf8.AppendRune(bytes, rune(b))
		}
		code = string(bytes)
	}
	if binary.LittleEndian.Uint32(result[12:]) != 0 {
		return "", &Error{Message: code}
	}
	return code, nil
}

// Close releases the memory of the instance. Compile starts a new one.
func (c *Compiler) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.release()
}

func (c *Compiler) release() {
	if c.m != nil {
		engine.ReleaseMemory(c.m)
		c.m = nil
	}
}
