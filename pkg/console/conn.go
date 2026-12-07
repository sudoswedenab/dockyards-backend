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
	"errors"
	"io"
	"sync"

	"github.com/gorilla/websocket"
)

// Conn wraps websocket.Conn, so we can implement our own methods on top of it
type Conn struct {
	conn             *websocket.Conn
	encodeBufferPool *sync.Pool
	encodeBufferSize int
}

// Conn returns the low-level websocket connection.
func (c *Conn) Conn() *websocket.Conn {
	return c.conn
}

func (c *Conn) Close() {
	if c.conn == nil {
		return
	}
	c.conn.Close()
	c.conn = nil
}

// WriteMessage encodes ClientMessage and sends it through the websocket connection.
// The current supported message type is BinaryMessage.
func (c *Conn) WriteMessage(message ClientMessage) error {
	buf := c.getBuffer()
	defer c.putBuffer(buf)

	return c.conn.WriteMessage(websocket.BinaryMessage, message.Encode(buf))
}

// ReadMessage reads messages from the websocket and parses them into something
// the console can use. It returns error if the websocket returns something
// we do not expect, or if parsing fails.
//
// This function returns io.EOF in case the socket has been closed.
func (c *Conn) ReadMessage() (ServerMessage, error) {
	_, raw, err := c.conn.ReadMessage()

	err = normalizeWebsocketError(err)
	if err != nil {
		return ServerMessage{}, err
	}

	return DecodeServerMessage(raw)
}

func normalizeWebsocketError(err error) error {
	var ce *websocket.CloseError
	if errors.As(err, &ce) {
		return errors.Join(err, io.EOF)
	}

	return err
}

func (c *Conn) getBuffer() *bytes.Buffer {
	buffer := c.encodeBufferPool.Get()
	if buffer == nil {
		return bytes.NewBuffer(make([]byte, 0, c.encodeBufferSize))
	}

	b := buffer.(*bytes.Buffer)
	b.Reset()

	return b
}

func (c *Conn) putBuffer(buf *bytes.Buffer) {
	if buf == nil {
		return
	}

	// Discard buffers that have grown to larger than the encode buffer size, since
	// otherwise the application memory usage may linger at some large value forever
	// just because of a short spike in memory usage on one or a couple messages.
	if buf.Cap() > c.encodeBufferSize {
		return
	}

	buf.Reset()
	c.encodeBufferPool.Put(buf)
}
