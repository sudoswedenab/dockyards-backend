package console

import (
	"context"
	"net/http"

	"github.com/coder/websocket"
)

type ServerConn struct {
	conn *websocket.Conn
}

func (c *ServerConn) Close() {
	if c.conn != nil {
		err := c.conn.Close(websocket.StatusNormalClosure, "")
		if err != nil {
			_ = c.conn.CloseNow()
		}

		c.conn = nil
	}
}

type AcceptOptions struct {
}

func Accept(w http.ResponseWriter, r *http.Request, options AcceptOptions) (*ServerConn, error) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		Subprotocols: []string{
			multiplexedProtocolName,
		},
	})
	if err != nil {
		return nil, err
	}

	return &ServerConn{conn}, nil
}

func (c *ServerConn) Write(ctx context.Context, message ServerMessage) error {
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

func (c *ServerConn) Read(ctx context.Context) (ClientMessage, error) {
	var result ClientMessage

	_, reader, err := c.conn.Reader(ctx)
	if err != nil {
		return result, err
	}

	_, err = result.ReadFrom(reader)

	return result, err
}

func (c *ServerConn) Connect(ctx context.Context, data ServerConnect) error {
	var m ServerMessage
	m.Kind = ServerMessageKindConnect
	m.Connect = data

	return c.Write(ctx, m)
}

func (c *ServerConn) Disconnect(ctx context.Context, data ServerDisconnect) error {
	var m ServerMessage
	m.Kind = ServerMessageKindDisconnect
	m.Disconnect = data

	return c.Write(ctx, m)
}

func (c *ServerConn) Input(ctx context.Context, data ServerInput) error {
	var m ServerMessage
	m.Kind = ServerMessageKindInput
	m.Input = data

	return c.Write(ctx, m)
}
