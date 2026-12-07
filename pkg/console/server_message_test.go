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
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/sudoswedenab/dockyards-backend/pkg/console"
)

func TestServerMessage(t *testing.T) {

	t.Run("test zero message encodes to invalid", func(t *testing.T) {
		t.Parallel()

		message := console.ServerMessage{}
		data := message.Encode(&bytes.Buffer{})
		require.Equal(t, 1, len(data))
		require.Equal(t, byte(0), data[0])
	})

	t.Run("test nil message decodes to zero message", func(t *testing.T) {
		t.Parallel()

		m, err := console.DecodeServerMessage(nil)
		require.NoError(t, err)
		require.Equal(t, console.ServerMessage{}, m)
	})

	t.Run("test empty message decodes to zero message", func(t *testing.T) {
		t.Parallel()

		m, err := console.DecodeServerMessage([]byte{})
		require.NoError(t, err)
		require.Equal(t, console.ServerMessage{}, m)
	})

	t.Run("test zero message decodes to zero message", func(t *testing.T) {
		t.Parallel()

		m, err := console.DecodeServerMessage([]byte{0})
		require.NoError(t, err)
		require.Equal(t, console.ServerMessage{}, m)
	})


	t.Run("test encode connect message", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		for i := range uint16(0xFFFF) {
			buf.Reset()

			m := console.ServerMessageConnect(i)
			actual := m.Encode(&buf)

			expected := [3]byte{
				'>',
				byte(i & 0xFF),
				byte((i >> 8) & 0xFF),
			}

			require.Equal(t, len(expected), len(actual), "message length is unexpected")
			require.Equal(t, expected[:], actual, "byte order of message has changed in an unexpected way")
		}
	})

	t.Run("test decode connect message", func(t *testing.T) {
		t.Parallel()

		for i := range uint16(0xFFFF) {
			data := [8]byte{
				'>',
				byte(i & 0xFF),
				byte((i >> 8) & 0xFF),
				'h',
				'e',
				'l',
				'l',
				'o',
			}

			m, err := console.DecodeServerMessage(data[:])
			require.NoError(t, err)

			require.Equal(t, console.ServerMessageKindConnect, m.Kind)
			require.Equal(t, i, m.Connect.StreamID)
		}
	})

	t.Run("test encode disconnect message", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		for i := range uint16(0xFFFF) {
			buf.Reset()

			m := console.ServerMessageDisconnect(i)
			actual := m.Encode(&buf)

			expected := [3]byte{
				'<',
				byte(i & 0xFF),
				byte((i >> 8) & 0xFF),
			}

			require.Equal(t, len(expected), len(actual), "message length is unexpected")
			require.Equal(t, expected[:], actual, "byte order of message has changed in an unexpected way")
		}
	})

	t.Run("test decode disconnect message", func(t *testing.T) {
		t.Parallel()

		for i := range uint16(0xFFFF) {
			data := [3]byte{
				'<',
				byte(i & 0xFF),
				byte((i >> 8) & 0xFF),
			}

			m, err := console.DecodeServerMessage(data[:])
			require.NoError(t, err)

			require.Equal(t, console.ServerMessageKindDisconnect, m.Kind)
			require.Equal(t, i, m.Disconnect.StreamID)
		}
	})

	t.Run("test encode input message", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		for i := range uint16(0xFFFF) {
			buf.Reset()

			m := console.ServerMessageInput(i, []byte("hello"))
			actual := m.Encode(&buf)

			expected := [8]byte{
				'.',
				byte(i & 0xFF),
				byte((i >> 8) & 0xFF),
				'h',
				'e',
				'l',
				'l',
				'o',
			}

			require.Equal(t, len(expected), len(actual), "message length is unexpected")
			require.Equal(t, expected[:], actual, "byte order of message has changed in an unexpected way")
		}
	})

	t.Run("test decode input message", func(t *testing.T) {
		t.Parallel()

		for i := range uint16(0xFFFF) {
			data := [8]byte{
				'.',
				byte(i & 0xFF),
				byte((i >> 8) & 0xFF),
				'h',
				'e',
				'l',
				'l',
				'o',
			}

			m, err := console.DecodeServerMessage(data[:])
			require.NoError(t, err)

			require.Equal(t, m.Kind, console.ServerMessageKindInput)
			require.Equal(t, m.Input.StreamID, i)
			require.Equal(t, m.Input.Data, []byte("hello"))
		}
	})
}
