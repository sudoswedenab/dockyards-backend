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

type ServerMessageKind uint8

const (
	ServerMessageKindZero       ServerMessageKind = 0
	ServerMessageKindInvalid    ServerMessageKind = 0
	ServerMessageKindConnect    ServerMessageKind = '>'
	ServerMessageKindDisconnect ServerMessageKind = '<'
	ServerMessageKindInput      ServerMessageKind = '.'
	ServerMessageKindResize     ServerMessageKind = '='
)

// Sent to client when connection as a response to ClientConnect when it
// is was successful.
type ServerConnect struct {
	StreamID     uint16
}

// Sent to to client when connection to a resource has been disconnected.
// This is also sent when ClientConnect fails.
type ServerDisconnect struct {
	StreamID uint16
}

// This is sent to the client for each connection when there is some input
// to be drawn.
type ServerInput struct {
	StreamID uint16
	Data     []byte
}

type ServerMessage struct {
	Connect    ServerConnect
	Disconnect ServerDisconnect
	Input      ServerInput

	Kind ServerMessageKind
}

var _ io.WriterTo = ServerMessage{}
var _ io.ReaderFrom = &ServerMessage{}

func (m *ServerMessage) StreamID() uint16 {
	switch m.Kind {
	case ServerMessageKindInvalid:
		return 0
	case ServerMessageKindConnect:
		return m.Connect.StreamID
	case ServerMessageKindDisconnect:
		return m.Disconnect.StreamID
	case ServerMessageKindInput:
		return m.Input.StreamID
	default:
		panic("non-exhaustive switch")
	}
}

func ServerMessageConnect(streamID uint16) ServerMessage {
	var m ServerMessage
	m.Kind = ServerMessageKindConnect
	m.Connect.StreamID = streamID

	return m
}

func ServerMessageDisconnect(streamID uint16) ServerMessage {
	var m ServerMessage
	m.Kind = ServerMessageKindDisconnect
	m.Disconnect.StreamID = streamID

	return m
}

func ServerMessageInput(streamID uint16, data []byte) ServerMessage {
	var m ServerMessage
	m.Kind = ServerMessageKindInput
	m.Input.StreamID = streamID
	m.Input.Data = data

	return m
}

// Deprecated: Use [DecodeServerMessage] instead.
func ParseServerMessage(raw []byte) (ServerMessage, error) {
    return DecodeServerMessage(raw)
}

func DecodeServerMessage(raw []byte) (ServerMessage, error) {
	if len(raw) == 0 {
		return ServerMessage{}, nil
	}

	b := bytes.NewBuffer(raw)

	var result ServerMessage
	_, err := result.ReadFrom(b)

	return result, err
}

func (m ServerMessage) WriteTo(w io.Writer) (int64, error) {
	if m.Kind == ServerMessageKindZero {
		return 0, nil
	}

	e := encoder{writer: w}

	if !e.writeByte(byte(m.Kind)) {
		return e.count, e.err
	}

	switch m.Kind {
	case ServerMessageKindInvalid:
		break
	case ServerMessageKindConnect:
		e.writeU16le(m.Connect.StreamID)
	case ServerMessageKindDisconnect:
		e.writeU16le(m.Disconnect.StreamID)
	case ServerMessageKindInput:
		e.writeU16le(m.Input.StreamID)
		e.writeBytes(m.Input.Data)
	default:
		panic("non-exhaustive switch")
	}

	return e.Finalize()
}

func (m *ServerMessage) ReadFrom(r io.Reader) (int64, error) {
	d := decoder{reader: r}

	*m = ServerMessage{}

	var rawKind byte
	if !d.readByte(&rawKind) {
		return 0, nil
	}
	m.Kind = ServerMessageKind(rawKind)

	switch m.Kind {
	case ServerMessageKindZero:
		break
	case ServerMessageKindConnect:
		if !d.readU16le(&m.Connect.StreamID) {
			return d.count, fmt.Errorf("could not decode stream id: %w", d.err)
		}
	case ServerMessageKindDisconnect:
		if !d.readU16le(&m.Disconnect.StreamID) {
			return d.count, fmt.Errorf("could not decode stream id: %w", d.err)
		}
	case ServerMessageKindInput:
		if !d.readU16le(&m.Input.StreamID) {
			return d.count, fmt.Errorf("could not decode stream id: %w", d.err)
		}
		if !d.readBytes(&m.Input.Data) {
			return d.count, fmt.Errorf("could not decode input data: %w", d.err)
		}
	default:
		return d.count, fmt.Errorf("unknown message kind '%c' (%d)", m.Kind, m.Kind)
	}

	return d.Finalize()
}

func (m ServerMessage) Encode(b *bytes.Buffer) []byte {
	_, err := m.WriteTo(b)
	if err != nil {
		panic(err) // bytes.Buffer Write is documented to never fail.
	}

	return b.Bytes()
}
