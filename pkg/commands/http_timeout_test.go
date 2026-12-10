package commands

import (
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// errWithin runs call and returns its error, failing the test if call hasn't
// returned after limit. A stalled call is left running until the test's stalling
// server is closed.
func errWithin(t *testing.T, limit time.Duration, call func() error) error {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		done <- call()
	}()
	select {
	case err := <-done:
		return err
	case <-time.After(limit):
		t.Fatalf("call still running after %s", limit)
		return nil
	}
}

// shortenTimeout sets client's timeout to timeout for the rest of the test.
func shortenTimeout(t *testing.T, client *http.Client, timeout time.Duration) {
	t.Helper()
	old := client.Timeout
	client.Timeout = timeout
	t.Cleanup(func() {
		client.Timeout = old
	})
}

func TestFetchCube_StalledFetchTimesOut(t *testing.T) {
	srv := stallingServer(t)
	shortenTimeout(t, cubeClient, 100*time.Millisecond)

	err := errWithin(t, 5*time.Second, func() error {
		_, err := fetchCube(srv.URL, "stall")
		return err
	})
	assert.Error(t, err)
}

func TestListHedronDrafts_StalledSearchTimesOut(t *testing.T) {
	srv := stallingServer(t)
	shortenTimeout(t, hedronClient, 100*time.Millisecond)
	oldURL := hedronBaseURL
	hedronBaseURL = srv.URL + "/stall"
	t.Cleanup(func() {
		hedronBaseURL = oldURL
	})

	err := errWithin(t, 5*time.Second, func() error {
		_, err := ListHedronDrafts("cube")
		return err
	})
	assert.Error(t, err)
}

func TestDownloadFile_StalledDownloadTimesOut(t *testing.T) {
	srv := stallingServer(t)
	shortenTimeout(t, hedronClient, 100*time.Millisecond)

	err := errWithin(t, 5*time.Second, func() error {
		return downloadFile(srv.URL+"/stall.jpg", filepath.Join(t.TempDir(), "deck-1.jpg"))
	})
	assert.Error(t, err)
}
