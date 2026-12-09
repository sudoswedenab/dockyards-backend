package console

import (
	"context"
	"errors"
	"sync"

	"github.com/coder/websocket"
)

type StreamHandler[T any] interface {
	HandleEvent(ctx context.Context, userData *T, conn *ServerConn, message ClientMessage)
}

type Authorizer[T any] interface {
	IsAllowed(ctx context.Context, userData *T, message ClientMessage) bool
}

type StreamManager[T any] struct {
	conn *ServerConn

	autorizationMutex sync.Mutex
	authorizationDidChange sync.Cond

	authorizer Authorizer[T]
	handler    StreamHandler[T]

	userData      [0xFFFF]T
	tags          [0xFFFF]uint16
}

func (m *StreamManager[_]) NotifyAuthorizationNeedsRefresh() {
	m.authorizationDidChange.Broadcast()
}

func (m *StreamManager[_]) Start(ctx context.Context) {

	go func() {
		m.autorizationMutex.Lock()
		m.authorizationDidChange.Wait()
		m.autorizationMutex.Unlock()

		for i, tag := range m.tags {
			if tag == 0 {
				continue
			}

			m.userData[i]
		}
	}()

	for {
		message, err := m.conn.Read(ctx)
		if errors.Is(err, context.Canceled) {
			return
		}
		if err != nil {
			// print
			continue
		}

		var handle StreamHandle

		handle.Index = message.StreamID()

		if message.Kind == ClientMessageKindConnect {
			if handle.Index == 0 {
				// print bad stream id
				continue
			}

			if handle.Tag == 0 {
				// print bad tag
				continue
			}

			if m.tags[handle.Index] != handle.Tag {
				// print this slot is used
				continue
			}

			m.tags[handle.Index] = handle.Tag
		}

		if m.tags[handle.Index] != handle.Tag {
			// trying to use slot after it has been disconnected
			continue
		}

		userData := &m.userData[handle.Index]
		if !m.authorizer.IsAllowed(ctx, userData, message) {
			// print not allowed
			continue
		}

		if message.Kind == ClientMessageKindDisconnect {
			if handle.Index == 0 {
				// print bad stream id
				continue
			}

			if handle.Tag == 0 {
				// print bad tag
				continue
			}

			if m.tags[handle.Index] != handle.Tag {
				// print this slot is used by something else
				continue
			}

			m.tags[handle.Index] = handle.Tag
		}

		m.handler.HandleEvent(ctx, userData, m.conn, message)
	}
}




type KubevirtConsole struct {
	mtx sync.Mutex

	resourceName string
	conn *websocket.Conn
}

type KubevirtConsoleManager struct {
}

var _ Authorizer[KubevirtConsole] = &KubevirtConsoleManager{}
var _ StreamHandler[KubevirtConsole] = &KubevirtConsoleManager{}

func (*KubevirtConsoleManager) HandleEvent(ctx context.Context, userData *KubevirtConsole, conn *ServerConn, message ClientMessage) {

	switch message.Kind {
	case ClientMessageKindConnect:
		userData.mtx.Lock()
		userData.resourceName = message.Connect.ResourceName
		var err error
		userData.conn, _, err = websocket.Dial(ctx, "kubevirturl", nil)
		if err != nil {
			_ = conn.Disconnect(ctx, ServerDisconnect{StreamID: message.StreamID()})
		}

		go func() {
			for {
				_, data, err := userData.conn.Read(ctx)
				if errors.Is(err, context.Canceled) {
					_ = conn.Disconnect(ctx, ServerDisconnect{StreamID: message.StreamID()})
					return
				}
				if err != nil {
					continue
				}

				err = conn.Input(ctx, ServerInput{
					StreamID: message.StreamID(),
					Data: data,
				})
				
				if errors.Is(err, context.Canceled) {
					return
				}

				if err != nil {
					continue
				}
			}
		}()

		userData.mtx.Unlock()

	case ClientMessageKindDisconnect:
		userData.mtx.Lock()
		userData.conn.Close(websocket.StatusGoingAway, "closed by client")
		userData.conn = nil
		userData.mtx.Unlock()

	case ClientMessageKindInput:
		userData.conn.Write(ctx, websocket.MessageBinary, message.Input.Data)

	case ClientMessageKindResize:
		// print kubevirt does not support this
	}

}

func (*KubevirtConsoleManager) IsAllowed(ctx context.Context, userData *KubevirtConsole, message ClientMessage) bool {
}
