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
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

const bufferSize = 10240

type AccessTokenFunc func() ([]byte, error)

type Dialer struct{}

func (*Dialer) DialContext(ctx context.Context, baseURL string, accessToken AccessTokenFunc) (*Conn, error) {
	strippedURL, isHTTPS := strings.CutPrefix(baseURL, "https://")
	strippedURL, _ = strings.CutPrefix(strippedURL, "http://")
	protocol := "ws"
	if isHTTPS {
		protocol = "wss"
	}
	baseURL = fmt.Sprintf("%s://%s", protocol, strippedURL)

	var err error
	dialer := &websocket.Dialer{
		ReadBufferSize:    bufferSize,
		WriteBufferSize:   bufferSize,
		EnableCompression: true,
		HandshakeTimeout:  45 * time.Second,
		Proxy:             websocket.DefaultDialer.Proxy,
	}

	if accessToken == nil {
		return nil, errors.New("websocket connection: access token is nil, should be func")
	}

	token, err := accessToken()
	if err != nil {
		return nil, err
	}

	b64Token := base64.URLEncoding.EncodeToString(token)
	dialer.Subprotocols = []string{
		"base64url.bearer.authorization.k8s.io." + b64Token,
		"multiplexed.console.dockyards.io",
	}

	websocketURL := fmt.Sprintf("%s/v1/virtualmachines/console", baseURL)

	conn, _, err := dialer.DialContext(ctx, websocketURL, http.Header{})
	if err != nil {
		return nil, err
	}

	return &Conn{conn}, err
}
