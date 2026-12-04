package cdp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type rpcRequest struct {
	ID        int64  `json:"id"`
	Method    string `json:"method"`
	Params    any    `json:"params,omitempty"`
	SessionID string `json:"sessionId,omitempty"`
}

type rpcError struct {
	Code    int64  `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) Error() string {
	return fmt.Sprintf("cdp error %d: %s", e.Code, e.Message)
}

type rpcMessage struct {
	ID        int64           `json:"id"`
	SessionID string          `json:"sessionId,omitempty"`
	Method    string          `json:"method,omitempty"`
	Params    json.RawMessage `json:"params,omitempty"`
	Result    json.RawMessage `json:"result,omitempty"`
	Error     *rpcError       `json:"error,omitempty"`
}

type queuedEvent struct {
	method    string
	sessionID string
	params    json.RawMessage
}

// Client multiplexes CDP commands and event callbacks over one WebSocket session.
type Client struct {
	ws        *wsConn
	nextID    atomic.Int64
	mu        sync.Mutex
	pending   map[int64]chan rpcMessage
	listeners map[string][]func(sessionID string, params json.RawMessage)
	eventCh   chan queuedEvent
	closed    chan struct{}
	closeOnce sync.Once
}

// Dial connects to a browser or target DevTools WebSocket endpoint.
func Dial(ctx context.Context, wsURL string) (*Client, error) {
	ws, err := dialWS(ctx, wsURL)
	if err != nil {
		return nil, err
	}
	c := &Client{
		ws:        ws,
		pending:   make(map[int64]chan rpcMessage),
		listeners: make(map[string][]func(string, json.RawMessage)),
		eventCh:   make(chan queuedEvent, 512),
		closed:    make(chan struct{}),
	}
	go c.readLoop()
	go c.dispatchLoop()
	return c, nil
}

// DiscoverPageTarget queries /json/list (falling back cleanly if empty) and returns targetId + wsURL.
func DiscoverPageTarget(ctx context.Context, baseHTTPURL string) (string, string, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	url := strings.TrimRight(baseHTTPURL, "/") + "/json/list"
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return "", "", err
	}
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return "", "", fmt.Errorf("fetch /json/list: %w", err)
	}
	defer resp.Body.Close()
	var targets []struct {
		ID                   string `json:"id"`
		Type                 string `json:"type"`
		URL                  string `json:"url"`
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&targets); err != nil {
		return "", "", err
	}
	for _, t := range targets {
		if t.Type == "page" && t.WebSocketDebuggerURL != "" {
			return t.ID, t.WebSocketDebuggerURL, nil
		}
	}
	return "", "", errors.New("no page target listed in /json/list")
}

// On subscribes to a CDP event name (e.g., "Network.requestWillBeSent" or "*").
func (c *Client) On(event string, fn func(sessionID string, params json.RawMessage)) {
	c.mu.Lock()
	c.listeners[event] = append(c.listeners[event], fn)
	c.mu.Unlock()
}

// AttachTarget attaches to a browser target with flatten=true multiplexing and returns sessionID.
func (c *Client) AttachTarget(ctx context.Context, targetID string) (string, error) {
	var out struct {
		SessionID string `json:"sessionId"`
	}
	err := c.Call(ctx, "", "Target.attachToTarget", map[string]any{
		"targetId": targetID,
		"flatten":  true,
	}, &out)
	if err != nil {
		return "", err
	}
	return out.SessionID, nil
}

// Call invokes a synchronous CDP RPC command and unmarshals result into out (if non-nil).
func (c *Client) Call(ctx context.Context, sessionID, method string, params any, out any) error {
	id := c.nextID.Add(1)
	ch := make(chan rpcMessage, 1)

	c.mu.Lock()
	select {
	case <-c.closed:
		c.mu.Unlock()
		return errors.New("cdp client closed")
	default:
	}
	c.pending[id] = ch
	c.mu.Unlock()

	cleanup := func() {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
	}

	payload, err := json.Marshal(rpcRequest{
		ID:        id,
		SessionID: sessionID,
		Method:    method,
		Params:    params,
	})
	if err != nil {
		cleanup()
		return err
	}

	if err := c.ws.writeFrame(0x1, payload); err != nil {
		cleanup()
		return fmt.Errorf("cdp send %s: %w", method, err)
	}

	select {
	case msg, ok := <-ch:
		if !ok {
			return fmt.Errorf("cdp connection closed during %s", method)
		}
		if msg.Error != nil {
			return msg.Error
		}
		if out != nil && len(msg.Result) > 0 {
			if err := json.Unmarshal(msg.Result, out); err != nil {
				return fmt.Errorf("decode %s result: %w", method, err)
			}
		}
		return nil
	case <-ctx.Done():
		cleanup()
		return fmt.Errorf("cdp %s canceled: %w", method, ctx.Err())
	case <-c.closed:
		cleanup()
		return fmt.Errorf("cdp closed during %s", method)
	}
}

func (c *Client) readLoop() {
	defer c.Close()
	for {
		raw, err := c.ws.readMessage()
		if err != nil {
			return
		}
		var msg rpcMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}
		if msg.ID != 0 {
			c.mu.Lock()
			ch := c.pending[msg.ID]
			delete(c.pending, msg.ID)
			c.mu.Unlock()
			if ch != nil {
				ch <- msg
			}
			continue
		}
		if msg.Method != "" {
			select {
			case c.eventCh <- queuedEvent{method: msg.Method, sessionID: msg.SessionID, params: msg.Params}:
			default:
				// Avoid stalling reader loop if downstream consumer saturated
			}
		}
	}
}

func (c *Client) dispatchLoop() {
	for {
		select {
		case ev := <-c.eventCh:
			c.mu.Lock()
			exact := append([]func(string, json.RawMessage){}, c.listeners[ev.method]...)
			wild := append([]func(string, json.RawMessage){}, c.listeners["*"]...)
			c.mu.Unlock()
			for _, fn := range exact {
				fn(ev.sessionID, ev.params)
			}
			for _, fn := range wild {
				fn(ev.sessionID, ev.params)
			}
		case <-c.closed:
			return
		}
	}
}

// Close closes the underlying WebSocket connection and fails pending calls cleanly.
func (c *Client) Close() error {
	var err error
	c.closeOnce.Do(func() {
		close(c.closed)
		err = c.ws.Close()
		c.mu.Lock()
		for id, ch := range c.pending {
			delete(c.pending, id)
			close(ch)
		}
		c.mu.Unlock()
	})
	return err
}
