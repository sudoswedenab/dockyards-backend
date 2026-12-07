// Copyright 2026 Sudo Sweden AB
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package console

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type AccessTokenFunc func() ([]byte, error)

type Dialer struct{
	// The following custom dial functions can be set to establish
	// connections to either the backend server or the proxy (if it
	// exists). The scheme of the dialed entity (either backend or
	// proxy) determines which custom dial function is selected:
	// either NetDialTLSContext for HTTPS or NetDialContext/NetDial
	// for HTTP. Since the "Proxy" function can determine the scheme
	// dynamically, it can make sense to set multiple custom dial
	// functions simultaneously.
	//
	// NetDial specifies the dial function for creating TCP connections. If
	// NetDial is nil, net.Dialer DialContext is used.
	// If "Proxy" field is also set, this function dials the proxy--not
	// the backend server.
	NetDial func(network, addr string) (net.Conn, error)

	// NetDialContext specifies the dial function for creating TCP connections. If
	// NetDialContext is nil, NetDial is used.
	// If "Proxy" field is also set, this function dials the proxy--not
	// the backend server.
	NetDialContext func(ctx context.Context, network, addr string) (net.Conn, error)

	// NetDialTLSContext specifies the dial function for creating TLS/TCP connections. If
	// NetDialTLSContext is nil, NetDialContext is used.
	// If NetDialTLSContext is set, Dial assumes the TLS handshake is done there and
	// TLSClientConfig is ignored.
	// If "Proxy" field is also set, this function dials the proxy (and performs
	// the TLS handshake with the proxy, ignoring TLSClientConfig). In this TLS proxy
	// dialing case the TLSClientConfig could still be necessary for TLS to the backend server.
	NetDialTLSContext func(ctx context.Context, network, addr string) (net.Conn, error)

	// Proxy specifies a function to return a proxy for a given
	// Request. If the function returns a non-nil error, the
	// request is aborted with the provided error.
	// If Proxy is nil or returns a nil *URL, no proxy is used.
	Proxy func(*http.Request) (*url.URL, error)

	// TLSClientConfig specifies the TLS configuration to use with tls.Client.
	// If nil, the default configuration is used.
	// If NetDialTLSContext is set, Dial assumes the TLS handshake
	// is done there and TLSClientConfig is ignored.
	TLSClientConfig *tls.Config

	// HandshakeTimeout specifies the duration for the handshake to complete.
	HandshakeTimeout time.Duration

	// ReadBufferSize and WriteBufferSize specify I/O buffer sizes in bytes. If a buffer
	// size is zero, then a useful default size is used. The I/O buffer sizes
	// do not limit the size of the messages that can be sent or received.
	ReadBufferSize, WriteBufferSize int

	// WriteBufferPool is a pool of buffers for write operations. If the value
	// is not set, then a default one will be provided.
	//
	// A pool is most useful when the application has a modest volume of writes
	// across a large number of connections.
	//
	// Applications should use a single pool for each unique value of
	// WriteBufferSize.
	//
	// The New() method of this pool will be overwritten by the implementation, so does
	// not need to be implemented by the caller.
	WriteBufferPool *sync.Pool

	// Jar specifies the cookie jar.
	// If Jar is nil, cookies are not sent in requests and ignored
	// in responses.
	Jar http.CookieJar
}

func (d *Dialer) DialContext(ctx context.Context, baseURL string, accessToken AccessTokenFunc) (*Conn, error) {
	switch {
	case strings.HasPrefix(baseURL, "https://"):
		baseURL = "wss://" + baseURL[len("https://"):]
	case strings.HasPrefix(baseURL, "http://"):
		baseURL = "ws://" + baseURL[len("http://"):]
	}

	if accessToken == nil {
		return nil, errors.New("websocket connection: access token is nil, should be func")
	}

	token, err := accessToken()
	if err != nil {
		return nil, err
	}

	writeBufferSize := d.WriteBufferSize
	if writeBufferSize <= 0 {
		writeBufferSize = goodDefaultBufferSize()
	}

	readBufferSize := d.ReadBufferSize
	if readBufferSize <= 0 {
		readBufferSize = goodDefaultBufferSize()
	}

	writeBufferPool := d.WriteBufferPool
	if writeBufferPool == nil {
		writeBufferPool = &sync.Pool{}
	}

	b64Token := base64.URLEncoding.EncodeToString(token)
	dialer := websocket.Dialer{
		NetDial: d.NetDial,
		NetDialContext: d.NetDialContext,
		NetDialTLSContext: d.NetDialTLSContext,
		Proxy: d.Proxy,
		TLSClientConfig: d.TLSClientConfig,
		HandshakeTimeout: d.HandshakeTimeout,
		ReadBufferSize: readBufferSize,
		WriteBufferSize: writeBufferSize,
		WriteBufferPool: writeBufferPool,
		Jar: d.Jar,
		Subprotocols: []string{
			"base64url.bearer.authorization.k8s.io." + b64Token,
			"multiplexed.console.dockyards.io",
		},
	}

	conn, _, err := dialer.DialContext(ctx, baseURL + "/v1/virtualmachines/console", http.Header{})
	if err != nil {
		return nil, err
	}

	return &Conn{conn}, err
}

func goodDefaultBufferSize() int {
	size := os.Getpagesize()
	if size > 0 {
		return size
	}

	// os.Getpagesize() is unlikely to fail, but could theoretically return 0
	// or a negative value, for instance if the function is stubbed out by the
	// runtime, which may happen in the case of WASM or similar.
	//
	// Most operating systems have a page size of 4Ki, but some newer use 16Ki,
	// so using the upper one here, since it means we do not waste the rest of
	// the page in this allocation and in the 4Ki OS case, 16Ki is exactly 4*4Ki
	// so we do not waste memory in that case either.
	return 4 * 4096
}
