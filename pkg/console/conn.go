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
	"fmt"

	"github.com/gorilla/websocket"
)

// Conn wraps websocket.Conn, so we can implement our own methods on top of it
type Conn struct {
	conn *websocket.Conn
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
	err := c.conn.WriteMessage(websocket.BinaryMessage, message.Encode(&bytes.Buffer{}))
	if err != nil {
		return errors.Join(errors.New("could not write message"), err)
	}

	return nil
}

// ReadMessage reads messages from the websocket and parses them into something
// the console can use. It returns error if the websocket returns something
// we do not expect, or if parsing fails.
func (c *Conn) ReadMessage() (ServerMessage, error) {
	_, raw, err := c.conn.ReadMessage()
	if err != nil {
		if websocket.IsUnexpectedCloseError(err, websocket.CloseAbnormalClosure) {
			return ServerMessage{}, err
		}

		return ServerMessage{}, nil
	}

	if raw == nil {
		return ServerMessage{}, errors.New("connection closed")
	}

	message, err := DecodeServerMessage(raw)
	if err != nil {
		return ServerMessage{}, fmt.Errorf("could not parse message: %s", err)
	}

	return message, nil
}
