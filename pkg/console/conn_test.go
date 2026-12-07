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

package console_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
	"github.com/sudoswedenab/dockyards-backend/pkg/console"
)

func TestConn(t *testing.T) {
	ctx := t.Context()
	upgrader := websocket.Upgrader{}

	t.Run("test echo sanity check", func(t *testing.T) {
		const streamID uint16 = 0xF00D

		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			mt, data, err := c.ReadMessage()
			require.NoError(t, err)

			require.Equal(t, websocket.BinaryMessage, mt)

			msg, err := console.DecodeClientMessage(data)
			require.NoError(t, err)

			require.Equal(t, console.ClientMessageKindInput, msg.Kind)
			require.Equal(t, streamID, msg.Input.StreamID)

			echo := console.ServerMessageInput(msg.Input.StreamID, msg.Input.Data)
			err = c.WriteMessage(websocket.BinaryMessage, echo.Encode(&bytes.Buffer{}))
			require.NoError(t, err)
		}))
		defer s.Close()

		dialer := console.Dialer{}
		c, err := dialer.DialContext(ctx, s.URL, func() ([]byte, error) {
			return []byte("access-token"), nil
		})
		require.NoError(t, err)
		defer c.Close()

		err = c.WriteMessage(console.ClientMessageInput(streamID, []byte("hello")))
		require.NoError(t, err)

		m, err := c.ReadMessage()
		require.NoError(t, err)

		require.Equal(t, console.ServerMessageKindInput, m.Kind)
		require.Equal(t, streamID, m.Input.StreamID)
	})

	t.Run("test client handles server socket close gracefully", func(t *testing.T) {
		const streamID uint16 = 0xCAFE

		connectionIsClosed := make(chan struct {})
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				t.Fatal(err)
			}

			c.Close()
			close(connectionIsClosed)
		}))
		defer s.Close()

		dialer := console.Dialer{}
		c, err := dialer.DialContext(ctx, s.URL, func() ([]byte, error) {
			return []byte("access-token"), nil
		})
		require.NoError(t, err)
		defer c.Close()

		<-connectionIsClosed

		// Writes to websocket closed by server is fine so long as we have not read all incoming messages.
		// This seems to be due to a TCP flush thingy. Because this is the behavior we're seeing, we should
		// test for it as well, so we know the behavior does not change under our feet.
		err = c.WriteMessage(console.ClientMessageInput(streamID, []byte("hello")))
		require.NoError(t, err)

		// Server is closed, so reading should give us io.EOF.
		m, err := c.ReadMessage()
		require.ErrorIs(t, err, io.EOF)
		require.Equal(t, console.ServerMessage{}, m)

		// Now that we've read all messages in the TCP stream, we expect the next read to fail.
		err = c.WriteMessage(console.ClientMessageInput(streamID, []byte("hello")))
		require.Error(t, err)
	})
}
