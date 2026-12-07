package network

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

// maxFailures is how many requests in a row may fail before giving up.
const maxFailures = 6

// A new public address can take a few seconds to work, so joining is retried.
const (
	joinAttempts = 5
	retryDelay   = 1500 * time.Millisecond
)

var errRaceStarted = errors.New("the race has already started")

// httpClient limits how long any single request may take.
var httpClient = &http.Client{Timeout: 5 * time.Second}

// Client is one player's connection to a session.
type Client struct {
	// Updates delivers the state of the session twice a second. It is closed
	// if the session is lost.
	Updates <-chan Lobby

	base, name string
	cancel     context.CancelFunc

	// Written by Report and read by the polling goroutine, hence atomic.
	position atomic.Int64
	millis   atomic.Int64
}

// Join connects to a session. Call Leave to disconnect.
func Join(address string) (*Client, error) {
	base := baseURL(address)

	first, err := request(http.MethodPost, base+"/join")
	for attempt := 1; attempt < joinAttempts && err != nil && err != errRaceStarted; attempt++ {
		time.Sleep(retryDelay)
		first, err = request(http.MethodPost, base+"/join")
	}
	if err != nil {
		return nil, err
	}

	// Cancelling ctx stops the polling.
	ctx, cancel := context.WithCancel(context.Background())
	updates := make(chan Lobby)
	c := &Client{Updates: updates, base: base, name: first.You, cancel: cancel}
	go c.poll(ctx, first, updates)

	return c, nil
}

// Report sets the progress to send with the next request. millis is the time
// taken, and stays zero until the whole text is typed.
func (c *Client) Report(position int, millis int64) {
	c.position.Store(int64(position))
	c.millis.Store(millis)
}

// Leave disconnects. It is best effort: if the host cannot be reached, it
// times the player out.
func (c *Client) Leave() {
	c.cancel()
	request(http.MethodGet, c.progressURL()) // deliver the last progress

	response, err := httpClient.Post(c.base+"/leave?name="+c.name, "", nil)
	if err == nil {
		response.Body.Close()
	}
}

func (c *Client) progressURL() string {
	// millis is read first: if it is set, the position read after it is final.
	millis := c.millis.Load()
	return fmt.Sprintf("%s/lobby?name=%s&pos=%d&ms=%d", c.base, c.name, c.position.Load(), millis)
}

// poll sends the first lobby, then asks for a new one every pollInterval.
func (c *Client) poll(ctx context.Context, lobby Lobby, updates chan<- Lobby) {
	defer close(updates)

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	failures := 0
	for failures < maxFailures {
		if failures == 0 {
			select {
			case updates <- lobby:
			case <-ctx.Done():
				return
			}
		}

		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}

		next, err := request(http.MethodGet, c.progressURL())
		if err != nil {
			failures++
			continue
		}
		lobby, failures = next, 0
	}
}

// request makes one call to the server and reads the lobby it answers with.
func request(method, url string) (Lobby, error) {
	var lobby Lobby

	r, err := http.NewRequest(method, url, nil)
	if err != nil {
		return lobby, err
	}
	response, err := httpClient.Do(r)
	if err != nil {
		return lobby, err
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusConflict:
		return lobby, errRaceStarted
	case http.StatusServiceUnavailable:
		return lobby, errors.New("the session is full or unavailable")
	default:
		return lobby, fmt.Errorf("the host answered: %s", response.Status)
	}

	// A lobby is small, so never read more than a few kilobytes.
	if err := json.NewDecoder(io.LimitReader(response.Body, 16<<10)).Decode(&lobby); err != nil {
		return lobby, err
	}
	if !valid(lobby) {
		return lobby, errors.New("the host sent an unexpected answer")
	}
	return lobby, nil
}

// baseURL completes an address. Public addresses use https.
func baseURL(address string) string {
	if strings.Contains(address, "://") {
		return address
	}
	return "https://" + address
}
