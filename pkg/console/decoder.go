package console

import (
	"encoding/binary"
	"io"
)

type decoder struct {
	reader io.Reader
	count int64
	err error

	hasReadFlexibleArrayMember bool
}

var _ io.Reader = &decoder{}

func (r *decoder) Read(data []byte) (int, error) {
	if r.hasReadFlexibleArrayMember {
		panic("only one slice or string is allowed to be put in a struct and it needs to be the last member")
	}

	c, err := r.reader.Read(data)
	r.count += int64(c)
	r.err = err

	return c, err
}

func (r *decoder) readByte(data *byte) bool {
	var buf [1]byte
	_, err := r.Read(buf[:])
	*data = buf[0]

	return err == nil
}

func (r *decoder) readU16le(data *uint16) bool {
	err := binary.Read(r, binary.LittleEndian, data)

	return err == nil
}

func (r *decoder) readBytes(data *[]byte) bool {
	if r.hasReadFlexibleArrayMember {
		panic("only one slice or string is allowed to be put in a struct and it needs to be the last member")
	}

	d, err := io.ReadAll(r.reader)
	*data = d

	r.count += int64(len(d))
	r.err = err

	r.hasReadFlexibleArrayMember = true

	return err == nil
}

func (r *decoder) readString(data *string) bool {
	var d []byte

	if !r.readBytes(&d) {
		return false
	}

	*data = string(d)

	return true
}

func (d *decoder) Finalize() (int64, error) {
	c := d.count
	err := d.err
	d.count = 0
	d.err = nil

	// Drain rest of bytes from reader.
	io.Copy(io.Discard, d.reader)

	return c, err
}
