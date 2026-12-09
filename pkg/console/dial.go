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
	"encoding/base64"
	"fmt"
	"net/http"

	"github.com/coder/websocket"
)

type DialOptions struct {
	// HTTPClient is used for the connection.
	// Its Transport must return writable bodies for WebSocket handshakes.
	// http.Transport does beginning with Go 1.12.
	HTTPClient *http.Client

	// HTTPHeader specifies the HTTP headers included in the handshake request.
	HTTPHeader http.Header

	// Host optionally overrides the Host HTTP header to send. If empty, the value
	// of URL.Host will be used.
	Host string

	Token []byte
}

// This is the protocol we want to use in the websocket connection.
// In the future, we may support more than this protocol, for instance
// we may choose to add a simplified console protocol or a protobuf based
// console protocol, but at the moment, this is the only one we support.
const multiplexedProtocolName = "multiplexed.console.dockyards.io"

func Dial(ctx context.Context, baseURL string, opts DialOptions) (*Conn, *http.Response, error) {
	url := baseURL + "/v1/virtualmachines/console"

	var subprotocols []string
	if opts.Token != nil {
		subprotocols = append(subprotocols, "base64url.bearer.authorization.k8s.io." + base64.URLEncoding.EncodeToString(opts.Token))
	}
	subprotocols = append(subprotocols, multiplexedProtocolName)

	conn, res, err := websocket.Dial(ctx, url, &websocket.DialOptions{
		HTTPClient: opts.HTTPClient,
		HTTPHeader: opts.HTTPHeader,
		Host: opts.Host,
		Subprotocols: subprotocols,
	})

	if err != nil {
		return nil, res, err
	}

	// We only support the multiplexed console protocol for now. In the future, we may have other protocols as well.
	foundProtocol := conn.Subprotocol()
	if foundProtocol != multiplexedProtocolName {
		_ = conn.CloseNow()
		return nil, nil, fmt.Errorf("expected server to communicate via %s protocol, but found '%s'", multiplexedProtocolName, foundProtocol)
	}

	wrappedConn := &Conn{
		conn: conn,
	}

	return wrappedConn, res, err
}
