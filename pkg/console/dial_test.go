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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/require"
	"github.com/sudoswedenab/dockyards-backend/api/jwt"
	"github.com/sudoswedenab/dockyards-backend/pkg/console"
)

func TestDial(t *testing.T) {
	t.Run("test dial adds correct API route", func(t *testing.T) {
		ctx := t.Context()

		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
				Subprotocols: []string{
					"multiplexed.console.dockyards.io",
				},
			})
			require.NoError(t, err)
			defer conn.Close(websocket.StatusGoingAway, "")

			require.Equal(t, "/v1/virtualmachines/console", r.URL.Path)
		}))
		defer s.Close()

		conn, res, err := console.Dial(ctx, s.URL, console.DialOptions{})
		require.NoError(t, err)
		require.Equal(t, res.StatusCode, http.StatusSwitchingProtocols)
		defer conn.Close()
	})

	t.Run("test access token is provided when set", func(t *testing.T) {
		ctx := t.Context()

		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Writing this header just as a precaution so the test does not establish a stream.
			w.WriteHeader(http.StatusBadRequest)

			token, err := jwt.TokenFromRequest(r)
			require.NoError(t, err)
			require.Equal(t, "some-access-token", token)
		}))
		defer s.Close()

		_, _, err := console.Dial(ctx, s.URL, console.DialOptions{
			Token: []byte("some-access-token"),
		})
		require.Error(t, err)
	})
}
