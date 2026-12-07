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
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
	"github.com/sudoswedenab/dockyards-backend/pkg/console"
)

var upgrader = websocket.Upgrader{}

func echo(t *testing.T) http.HandlerFunc {
	t.Helper()
	required := require.New(t)
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := upgrader.Upgrade(w, r, nil)
		required.NoError(err)
		defer c.Close()
		var i int
		for {
			mt, message, err := c.ReadMessage()
			// Handling nil-message issues when connection closes.
			if message == nil {
				return
			}
			required.NoError(err, "%d: %d, %s", i, mt, message)
			required.Equal(websocket.BinaryMessage, mt)

			msg, err := console.DecodeClientMessage(message)
			required.NoError(err)

			err = c.WriteMessage(mt, fmt.Appendf(nil, "%s[%d]", msg.Encode(&bytes.Buffer{}), i))
			required.NoError(err)
			i++
		}
	}
}

func TestWebsocketSendReceive(t *testing.T) {
	ctx := t.Context()

	// Create test server with the echo handler.
	s := httptest.NewServer(http.HandlerFunc(echo(t)))
	defer s.Close()

	c, err := (&console.Dialer{}).DialContext(ctx, s.URL, func() ([]byte, error) {
		return []byte("access-token"), nil
	})
	require.NoError(t, err)
	defer c.Close()

	var messages = make(chan console.ClientMessage, 1024)

	go func(required require.Assertions) {
		for message := range messages {
			err := c.WriteMessage(message)
			required.NoError(err, "WriteMessage")
		}
	}(*require.New(t))

	// Send message to server, read response and check to see if it's what we expect.
	for i := range 10 {
		required := require.New(t)

		messages <- console.ClientMessageInput(1, []byte("hello"))

		p, err := c.ReadMessage()
		required.NoError(err, "ReadMessage[%d]", i)

		expected := fmt.Sprintf("%s[%d]", "hello", i)
		required.Equal(expected, string(p.Input.Data))
	}
}
