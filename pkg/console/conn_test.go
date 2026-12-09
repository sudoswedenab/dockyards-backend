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
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/require"
	"github.com/sudoswedenab/dockyards-backend/pkg/console"
)

func TestConn(t *testing.T) {
	t.Run("test echo sanity check", func(t *testing.T) {
		ctx := t.Context()

		const streamID uint16 = 0xF00D

		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
				Subprotocols: []string{
					"multiplexed.console.dockyards.io",
				},
			})
			require.NoError(t, err)
			defer conn.CloseNow()

			mt, data, err := conn.Read(ctx)
			require.NoError(t, err)

			require.Equal(t, websocket.MessageBinary, mt)

			msg, err := console.DecodeClientMessage(data)
			require.NoError(t, err)

			require.Equal(t, console.ClientMessageKindInput, msg.Kind)
			require.Equal(t, streamID, msg.Input.StreamID)

			writer, err := conn.Writer(ctx, websocket.MessageBinary)
			require.NoError(t, err)

			response := console.ServerMessageInput(msg.StreamID(), msg.Input.Data)
			_, err = response.WriteTo(writer)
			require.NoError(t, err)
			err = writer.Close()
			require.NoError(t, err)
		}))
		defer s.Close()

		c, _, err := console.Dial(ctx, s.URL, console.DialOptions{})
		require.NoError(t, err)
		defer c.Close()

		data := []byte("hello")
		err = c.Input(ctx, console.ClientInput{
			StreamID: streamID,
			Data: data,
		})
		require.NoError(t, err)

		m, err := c.Read(ctx)
		require.NoError(t, err)

		require.Equal(t, console.ServerMessageKindInput, m.Kind)
		require.Equal(t, streamID, m.Input.StreamID)
		require.Equal(t, data, m.Input.Data)
	})

	t.Run("test client handles server socket abrupt close gracefully", func(t *testing.T) {
		ctx := t.Context()

		connectionIsClosed := make(chan struct {})
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
				Subprotocols: []string{
					"multiplexed.console.dockyards.io",
				},
			})
			require.NoError(t, err)

			err = conn.CloseNow()
			require.NoError(t, err)
			close(connectionIsClosed)
		}))
		defer s.Close()

		conn, _, err := console.Dial(ctx, s.URL, console.DialOptions{})
		require.NoError(t, err)
		defer conn.Close()

		<-connectionIsClosed

		// Writes to websocket closed by server is fine according to the underlying websocket library.
		// this is strange to some extent, but it is the behavior we're seeing, so we should
		// test for it as well, so we know the behavior does not change under our feet.
		err = conn.Input(ctx, console.ClientInput{0xCAFE, []byte("hello")})
		require.NoError(t, err)

		// Server is closed, so reading should give us io.EOF.
		m, err := conn.Read(ctx)
		require.ErrorIs(t, err, io.EOF)
		require.Equal(t, console.ServerMessage{}, m)

		// Writes are still fine after having read the last websocket message too.
		// This is strange to some extent, but it is the behavior we're seeing, so we should
		// test for it as well, so we know the behavior does not change under our feet.
		err = conn.Input(ctx, console.ClientInput{0xCAFE, []byte("hello")})
		require.NoError(t, err)
	})
}
