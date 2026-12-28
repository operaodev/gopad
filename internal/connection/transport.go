package connection

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/ble"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/operaodev/gopad/internal/controller/keylinker"
)

// Transport adapts an NSGo ble.Connection to the KeyLinker frame channel.
type Transport struct {
	cx            *core.Scope
	conn          *ble.Connection
	serviceUUIDs  []string
	writeChar     ble.Characteristic
	writeType     ble.WriteType
	notifyChar    ble.Characteristic
	sub           *ble.Subscription
	notifications chan []byte
	mu            sync.RWMutex
	closed        bool
	closeOnce     sync.Once
}

// NewTransport discovers the compatible service and subscribes to its
// notification characteristic, reporting the ready transport through done.
func NewTransport(cx *core.Scope, conn *ble.Connection, done func(*Transport, error)) {
	t := &Transport{
		cx:            cx,
		conn:          conn,
		notifications: make(chan []byte, 256),
	}
	if conn == nil {
		done(nil, errors.New("ble transport: nil connection"))
		return
	}
	err := conn.DiscoverServices(func(services []ble.Service, err error) {
		if err != nil {
			done(nil, err)
			return
		}
		t.serviceUUIDs = make([]string, 0, len(services))
		for _, service := range services {
			t.serviceUUIDs = append(t.serviceUUIDs, service.UUID.String())
		}
		t.tryService(services, 0, done)
	})
	if err != nil {
		done(nil, err)
	}
}

func (t *Transport) tryService(services []ble.Service, index int, done func(*Transport, error)) {
	if index >= len(services) {
		done(nil, errors.New("ble transport: KeyLinker service not found"))
		return
	}
	service := services[index]
	if !keylinker.IsCompatibleService(service.UUID.String()) {
		t.tryService(services, index+1, done)
		return
	}
	err := service.DiscoverCharacteristics(func(chars []ble.Characteristic, err error) {
		if err != nil {
			t.tryService(services, index+1, done)
			return
		}
		var (
			writeChar  ble.Characteristic
			notifyChar ble.Characteristic
			hasWrite   bool
			hasNotify  bool
			writeReq   bool
		)
		for _, ch := range chars {
			canWriteReq := ch.Properties&ble.PropertyWrite != 0
			canWriteCmd := ch.Properties&ble.PropertyWriteWithoutResponse != 0
			if canWriteReq || canWriteCmd {
				if !hasWrite || strings.EqualFold(ch.UUID.String(), keylinker.WriteCharUUID) {
					writeChar = ch
					hasWrite = true
					writeReq = canWriteReq
				}
			}
			canNotify := ch.Properties&ble.PropertyNotify != 0
			canIndicate := ch.Properties&ble.PropertyIndicate != 0
			if canNotify || canIndicate {
				if !hasNotify || strings.EqualFold(ch.UUID.String(), keylinker.NotifyCharUUID) {
					notifyChar = ch
					hasNotify = true
				}
			}
		}
		if !hasWrite || !hasNotify {
			t.tryService(services, index+1, done)
			return
		}
		writeType := ble.WriteWithResponse
		if !writeReq {
			writeType = ble.WriteWithoutResponse
		}
		sub, err := notifyChar.Subscribe(t.deliver, func(error) {})
		if err != nil {
			t.tryService(services, index+1, done)
			return
		}
		t.writeChar = writeChar
		t.writeType = writeType
		t.notifyChar = notifyChar
		t.sub = sub
		// NSGo's BLE subscription enables notifications asynchronously on
		// some backends (notably BlueZ). Give the CCCD write time to settle
		// before the controller handshake starts.
		time.AfterFunc(200*time.Millisecond, func() {
			t.cx.Post(func() {
				if t.closed {
					return
				}
				done(t, nil)
			})
		})
	})
	if err != nil {
		t.tryService(services, index+1, done)
	}
}

func (t *Transport) deliver(data []byte) {
	t.mu.RLock()
	closed := t.closed
	t.mu.RUnlock()
	if closed {
		return
	}
	copied := append([]byte(nil), data...)
	select {
	case t.notifications <- copied:
	default:
	}
}

// Write sends one frame through the write characteristic.
func (t *Transport) Write(ctx context.Context, frame []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	t.mu.RLock()
	closed := t.closed
	writeChar := t.writeChar
	writeType := t.writeType
	t.mu.RUnlock()
	if closed {
		return keylinker.ErrClosed
	}
	done := make(chan error, 1)
	t.cx.Post(func() {
		err := writeChar.Write(frame, ble.WriteOptions{Type: writeType}, func(err error) {
			select {
			case done <- err:
			default:
			}
		})
		if err != nil {
			select {
			case done <- err:
			default:
			}
		}
	})
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (t *Transport) Notifications() <-chan []byte { return t.notifications }

func (t *Transport) ServiceUUIDs() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return append([]string(nil), t.serviceUUIDs...)
}

func (t *Transport) Close() error {
	t.closeOnce.Do(func() {
		t.mu.Lock()
		t.closed = true
		sub := t.sub
		t.sub = nil
		t.mu.Unlock()
		if sub != nil {
			t.cx.Post(func() { sub.Close() })
		}
	})
	return nil
}
