package api

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/evanw/esbuild/internal/test"
)

func TestSlowEventStreamDoesNotBlockBroadcast(t *testing.T) {
	slowStream := make(chan serverSentEvent, eventStreamQueueSize)
	fastStream := make(chan serverSentEvent, eventStreamQueueSize)
	slowReceived := make(chan struct{})
	releaseSlow := make(chan struct{})
	fastEvents := make(chan serverSentEvent, eventStreamQueueSize+2)

	h := &apiHandler{
		absOutputDir:  "/out",
		currentHashes: map[string]string{"/out/1.js": "old"},
		activeStreams: []chan serverSentEvent{slowStream, fastStream},
	}

	// Simulate a stream writer that receives an event and then blocks writing it.
	go func() {
		<-slowStream
		close(slowReceived)
		<-releaseSlow
		for range slowStream {
		}
	}()

	// Simulate a continuously reading stream.
	go func() {
		for event := range fastStream {
			fastEvents <- event
		}
	}()

	cleanup := func() {
		h.mutex.Lock()
		for _, stream := range h.activeStreams {
			close(stream)
		}
		h.activeStreams = nil
		h.mutex.Unlock()
	}

	defer func() {
		close(releaseSlow)
		cleanup()
	}()

	broadcast := func(name string) bool {
		done := make(chan struct{})
		go func() {
			h.broadcastBuildResult(BuildResult{}, map[string]string{"/out/" + name + ".js": "new"})
			close(done)
		}()
		select {
		case <-done:
			return true
		case <-time.After(250 * time.Millisecond):
			return false
		}
	}

	expectFastEvent := func(expected string) {
		t.Helper()
		select {
		case event := <-fastEvents:
			if event.event != "change" || !strings.Contains(event.data, expected) {
				t.Fatalf("Unexpected event for %s: %#v", expected, event)
			}
		case <-time.After(time.Second):
			t.Fatalf("Fast stream did not receive event for %s", expected)
		}
	}

	for i := 1; i <= eventStreamQueueSize+2; i++ {
		name := fmt.Sprintf("%d", i)
		if !broadcast(name) {
			if i == 1 {
				t.Fatal("First broadcast was blocked")
			}
			t.Fatal("A slow stream blocked a subsequent broadcast")
		}
		if i == 1 {
			select {
			case <-slowReceived:
			case <-time.After(time.Second):
				t.Fatal("Slow stream did not receive the first event")
			}
		}
		expectFastEvent("/" + name + ".js")
	}

	// Cleanup must still be able to take the same mutex used by broadcasts.
	cleanupDone := make(chan struct{})
	go func() {
		cleanup()
		close(cleanupDone)
	}()
	select {
	case <-cleanupDone:
	case <-time.After(time.Second):
		t.Fatal("Cleanup was blocked by a slow stream")
	}
}

func TestStripDirPrefix(t *testing.T) {
	expectSuccess := func(path string, prefix string, allowedSlashes string, expected string) {
		t.Helper()
		t.Run(fmt.Sprintf("path=%s prefix=%s slashes=%s", path, prefix, allowedSlashes), func(t *testing.T) {
			t.Helper()
			observed, ok := stripDirPrefix(path, prefix, allowedSlashes)
			if !ok {
				t.Fatalf("Unexpected failure")
			}
			test.AssertEqualWithDiff(t, observed, expected)
		})
	}

	expectFailure := func(path string, prefix string, allowedSlashes string) {
		t.Helper()
		t.Run(fmt.Sprintf("path=%s prefix=%s slashes=%s", path, prefix, allowedSlashes), func(t *testing.T) {
			t.Helper()
			_, ok := stripDirPrefix(path, prefix, allowedSlashes)
			if ok {
				t.Fatalf("Unexpected success")
			}
		})
	}

	// Note: People sometimes set "outdir" to "/" and expect that to work:
	// https://github.com/evanw/esbuild/issues/3027

	expectSuccess(`/foo/bar/baz`, ``, `/`, `/foo/bar/baz`)
	expectSuccess(`/foo/bar/baz`, `/`, `/`, `foo/bar/baz`)
	expectSuccess(`/foo/bar/baz`, `/foo`, `/`, `bar/baz`)
	expectSuccess(`/foo/bar/baz`, `/foo/bar`, `/`, `baz`)
	expectSuccess(`/foo/bar/baz`, `/foo/bar/baz`, `/`, ``)
	expectSuccess(`/foo/bar//baz`, `/foo/bar`, `/`, `/baz`)
	expectSuccess(`C:\foo\bar\baz`, ``, `\/`, `C:\foo\bar\baz`)
	expectSuccess(`C:\foo\bar\baz`, `C:`, `\/`, `foo\bar\baz`)
	expectSuccess(`C:\foo\bar\baz`, `C:\`, `\/`, `foo\bar\baz`)
	expectSuccess(`C:\foo\bar\baz`, `C:\foo`, `\/`, `bar\baz`)
	expectSuccess(`C:\foo\bar\baz`, `C:\foo\bar`, `\/`, `baz`)
	expectSuccess(`C:\foo\bar\baz`, `C:\foo\bar\baz`, `\/`, ``)
	expectSuccess(`C:\foo\bar\\baz`, `C:\foo\bar`, `\/`, `\baz`)
	expectSuccess(`C:\foo\bar/baz`, `C:\foo\bar`, `\/`, `baz`)

	expectFailure(`/foo/bar`, `/foo/ba`, `/`)
	expectFailure(`/foo/bar`, `/fo`, `/`)
	expectFailure(`C:\foo\bar`, `C:\foo\ba`, `\/`)
	expectFailure(`C:\foo\bar`, `C:\fo`, `\/`)
	expectFailure(`C:/foo/bar`, `C:\foo`, `\/`)
}
