// Copyright 2026 Sudo Sweden AB
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package console

import (
	"bytes"
	"fmt"
	"io"
)

type ClientMessageKind uint8

const (
	ClientMessageKindZero       ClientMessageKind = 0
	ClientMessageKindInvalid    ClientMessageKind = 0
	ClientMessageKindConnect    ClientMessageKind = '>'
	ClientMessageKindDisconnect ClientMessageKind = '<'
	ClientMessageKindInput      ClientMessageKind = '.'
	ClientMessageKindResize     ClientMessageKind = '='
)

// This is sent to the server when start using a resource.
// The server responds with either ServerConnect or ServerDisconnect.
type ClientConnect struct {
	// Console multiplexes multiple sessions through the same websocket connection
	// This field is used as a way of distinguishing the different streams.
	// The client is responsible for choosing a unique identifier.
	// It is erronious to call connect with the same ID twice.
	// It is also erronious to use different connection IDs for the same resource name.
	StreamID     uint16
	ResourceName string // namespace/name
}

// This is sent to the server when we want to stop using a resource.
type ClientDisconnect struct {
	StreamID uint16
}

// This is sent to the server when there is keyboard activity.
type ClientInput struct {
	StreamID uint16
	Data     []byte
}

// This is sent to the server when the console window is resized.
type ClientResize struct {
	StreamID uint16
	Rows     uint16
	Cols     uint16
	XPixel   uint16 // width in pixels
	YPixel   uint16 // height in pixels
}

type ClientMessage struct {
	Connect    ClientConnect
	Disconnect ClientDisconnect
	Input      ClientInput
	Resize     ClientResize

	Kind ClientMessageKind
}

var _ io.WriterTo = ClientMessage{}
var _ io.ReaderFrom = &ClientMessage{}

func (m *ClientMessage) StreamID() uint16 {
	switch m.Kind {
	case ClientMessageKindInvalid:
		return 0
	case ClientMessageKindConnect:
		return m.Connect.StreamID
	case ClientMessageKindDisconnect:
		return m.Disconnect.StreamID
	case ClientMessageKindInput:
		return m.Input.StreamID
	case ClientMessageKindResize:
		return m.Resize.StreamID
	default:
		panic("non-exhaustive switch")
	}
}

func ClientMessageConnect(streamID uint16, resourceName string) ClientMessage {
	var m ClientMessage
	m.Kind = ClientMessageKindConnect
	m.Connect.StreamID = streamID
	m.Connect.ResourceName = resourceName

	return m
}

func ClientMessageDisconnect(streamID uint16) ClientMessage {
	var m ClientMessage
	m.Kind = ClientMessageKindDisconnect
	m.Disconnect.StreamID = streamID

	return m
}

func ClientMessageInput(streamID uint16, data []byte) ClientMessage {
	var m ClientMessage
	m.Kind = ClientMessageKindInput
	m.Input.StreamID = streamID
	m.Input.Data = data

	return m
}

func ClientMessageResize(streamID uint16, rows uint16, cols uint16, xpixel uint16, ypixel uint16) ClientMessage {
	var m ClientMessage
	m.Kind = ClientMessageKindResize
	m.Resize.StreamID = streamID
	m.Resize.Rows = rows
	m.Resize.Cols = cols
	m.Resize.XPixel = xpixel
	m.Resize.YPixel = ypixel

	return m
}

func DecodeClientMessage(raw []byte) (ClientMessage, error) {
	if len(raw) == 0 {
		return ClientMessage{}, nil
	}

	b := bytes.NewBuffer(raw)

	var result ClientMessage
	_, err := result.ReadFrom(b)

	return result, err
}

func (m ClientMessage) WriteTo(w io.Writer) (int64, error) {
	if m.Kind == ClientMessageKindZero {
		return 0, nil
	}

	e := encoder{writer: w}

	if !e.writeByte(byte(m.Kind)) {
		return e.count, e.err
	}

	switch m.Kind {
	case ClientMessageKindInvalid:
		break
	case ClientMessageKindConnect:
		e.writeU16le(m.Connect.StreamID)
		e.writeString(m.Connect.ResourceName)
	case ClientMessageKindDisconnect:
		e.writeU16le(m.Disconnect.StreamID)
	case ClientMessageKindInput:
		e.writeU16le(m.Input.StreamID)
		e.writeBytes(m.Input.Data)
	case ClientMessageKindResize:
		e.writeU16le(m.Resize.StreamID)
		e.writeU16le(m.Resize.Rows)
		e.writeU16le(m.Resize.Cols)
		e.writeU16le(m.Resize.XPixel)
		e.writeU16le(m.Resize.YPixel)
	default:
		panic("non-exhaustive switch")
	}

	return e.Finalize()
}

func (m *ClientMessage) ReadFrom(r io.Reader) (int64, error) {
	d := decoder{reader: r}

	var rawKind byte
	d.readByte(&rawKind)
	m.Kind = ClientMessageKind(rawKind)

	switch m.Kind {
	case ClientMessageKindZero:
		break
	case ClientMessageKindConnect:
		if !d.readU16le(&m.Connect.StreamID) {
			return d.count, fmt.Errorf("could not decode stream id at offset %d: %w", d.count, d.err)
		}
		if !d.readString(&m.Connect.ResourceName) {
			return d.count, fmt.Errorf("could not decode resource name at offset %d: %w", d.count, d.err)
		}
	case ClientMessageKindDisconnect:
		if !d.readU16le(&m.Disconnect.StreamID) {
			return d.count, fmt.Errorf("could not decode stream id at offset %d: %w", d.count, d.err)
		}
	case ClientMessageKindInput:
		if !d.readU16le(&m.Input.StreamID) {
			return d.count, fmt.Errorf("could not decode stream id at offset %d: %w", d.count, d.err)
		}
		if !d.readBytes(&m.Input.Data) {
			return d.count, fmt.Errorf("could not decode input data at offset %d: %w", d.count, d.err)
		}
	case ClientMessageKindResize:
		if !d.readU16le(&m.Resize.StreamID) {
			return d.count, fmt.Errorf("could not decode stream id at offset %d: %w", d.count, d.err)
		}
		if !d.readU16le(&m.Resize.Rows) {
			return d.count, fmt.Errorf("could not decode rows at offset %d: %w", d.count, d.err)
		}
		if !d.readU16le(&m.Resize.Cols) {
			return d.count, fmt.Errorf("could not decode cols at offset %d: %w", d.count, d.err)
		}
		if !d.readU16le(&m.Resize.XPixel) {
			return d.count, fmt.Errorf("could not decode xpixel at offset %d: %w", d.count, d.err)
		}
		if !d.readU16le(&m.Resize.YPixel) {
			return d.count, fmt.Errorf("could not decode ypixel at offset %d: %w", d.count, d.err)
		}
	default:
		return d.count, fmt.Errorf("unknown message kind '%c' (%d)", m.Kind, m.Kind)
	}

	return d.Finalize()
}

func (m ClientMessage) Encode(b *bytes.Buffer) []byte {
	_, err := m.WriteTo(b)
	if err != nil {
		panic(err) // bytes.Buffer Write is documented to never fail.
	}

	return b.Bytes()
}
