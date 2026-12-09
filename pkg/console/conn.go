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
	"context"

	"github.com/coder/websocket"
)

type Conn struct {
	conn *websocket.Conn
}

func (c *Conn) Conn() *websocket.Conn {
	return c.conn
}

func (c *Conn) Close() {
	if c.conn != nil {
		err := c.conn.Close(websocket.StatusNormalClosure, "")
		if err != nil {
			_ = c.conn.CloseNow()
		}
		c.conn = nil
	}
}

func (c *Conn) Write(ctx context.Context, message ClientMessage) error {
	writer, err := c.conn.Writer(ctx, websocket.MessageBinary)
	if err != nil {
		return err
	}

	_, err = message.WriteTo(writer)
	if err != nil {
		return err
	}

	return writer.Close()
}

func (c *Conn) Read(ctx context.Context) (ServerMessage, error) {
	var result ServerMessage

	_, reader, err := c.conn.Reader(ctx)
	if err != nil {
		return result, err
	}

	_, err = result.ReadFrom(reader)
	if err != nil {
		return result, err
	}

	return result, err
}

func (c *Conn) Input(ctx context.Context, data ClientInput) error {
	var message ClientMessage
	message.Kind = ClientMessageKindInput
	message.Input = data

	return c.Write(ctx, message)
}

func (c *Conn) Connect(ctx context.Context, data ClientConnect) error {
	var message ClientMessage
	message.Kind = ClientMessageKindInput
	message.Connect = data

	return c.Write(ctx, message)
}

func (c *Conn) Disconnect(ctx context.Context, data ClientDisconnect) error {
	var message ClientMessage
	message.Kind = ClientMessageKindInput
	message.Disconnect = data

	return c.Write(ctx, message)
}

func (c *Conn) Resize(ctx context.Context, data ClientResize) error {
	var message ClientMessage
	message.Kind = ClientMessageKindResize
	message.Resize = data

	return c.Write(ctx, message)
}
