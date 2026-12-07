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

	// EncodeBufferPool is a pool of buffers for encoding messages before writing them.
	// If this is not set, then a default one will be provided.
	//
	// Applications should use a single pool for each unique value of
	// WriteBufferSize.
	//
	// The New() method of this pool will be overwritten by the implementation, so does
	// not need to be implemented by the caller.
	EncodeBufferPool *sync.Pool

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

	encodeBufferPool := d.EncodeBufferPool
	if encodeBufferPool == nil {
		encodeBufferPool = &sync.Pool{}
	}

    // We need to set this to nil for thread safety:
    // We do not trust the user to specify the correct looking function here,
    // namely one which returns the correctly sized bytes.Buffer.
    // Because of this, we provide the implementation for the user instead.
    // However, if we set the implementation here, it would need to bind an
    // argument to the function, namely the size, because the signature of this
    // function does not take any arguments. This means that the pointer value
    // for this function could be different when calling this function twice.
    // This is a race condition which could lead to a panic.
    // Our solution to this is to set this to nil, which is also technically a
    // race, but since each thread concurs that the value shall be nil, it is 
    // effectively not a race. When this value is nil, it means that the pool
    // will return nil on Get(), this is what we monitor to know when we need
    // to construct a new bytes.Buffer.
	encodeBufferPool.New = nil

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

	return &Conn{
		conn: conn,
		encodeBufferPool: encodeBufferPool,
		encodeBufferSize: writeBufferSize, // Encodes and writes will be just about the same size, so using the same variable for both.
	}, nil
}

func goodDefaultBufferSize() int {
    // Using OS page size here as buffer size, since when programs allocate
    // memory, the interface used to the OS to do so always gives you at least
    // one page and the memory is always aligned to the next page. This means
    // that if we were to allocate, say, half a page, we would get the whole
    // page, just that our program doesn't use the other half, this would be
    // wasteful. If we allocate a byte more than the page size, we would get
    // two pages from the OS. Which means that we would waste even more memory.
    // It is worth mentioning that we _could_ use smaller power of two sizes as
    // well, which would be okay, since the memory allocator used by the go runtime
    // is very likely to have pools of memory sized by powers of two that it
    // can just give. If the buffer size was 24 for instance, go would likely give
    // us an allocation of size 32, just that we wouldn't be using all of it
    // (which would again be wasteful). However, that is still not the preferred
    // size since this would mean that there would be a bigger risk that go
    // wouldn't be able to yield back memory to the kernel, since if another
    // part of the program were to allocate something on the heap, it may
    // allocate something in the middle of two buffer pools and when the buffer
    // pools have been freed, we may still have that object around, which would
    // mean that we cannot free that page of memory. When doing large allocations
    // that are page aligned, the go runtime can yield back the whole page at once
    // to the kernel once/if it decides we should not keep that buffer around.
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
