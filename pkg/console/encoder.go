package console

import (
	"encoding/binary"
	"io"
)

type encoder struct {
	writer io.Writer
	count int64
	err error
}

var _ io.Writer = &encoder{}

func (e *encoder) Write(data []byte) (int, error) {
	if e.err != nil {
		return 0, e.err
	}

	c, err := e.writer.Write(data)
	e.count += int64(c)
	e.err = err
	return c, err
}

func (e *encoder) writeByte(b byte) bool {
	_, err := e.Write([]byte{b})
	
	return err == nil
}

func (e *encoder) writeU16le(data uint16) bool {
	err := binary.Write(e, binary.LittleEndian, data)

	return err == nil
}

func (e *encoder) writeBytes(data []byte) bool {
	_, err := e.Write(data)

	return err == nil
}

func (e *encoder) writeString(data string) bool {
	return e.writeBytes([]byte(data))
}

func (e *encoder) Finalize() (int64, error) {
	c := e.count
	err := e.err
	e.count = 0
	e.err = nil

	return c, err
}
