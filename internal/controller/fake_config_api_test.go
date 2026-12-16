/*
Copyright 2024.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"
)

// fakeConfigAPI stands in for the Chronosphere Config API: it records every
// request and answers with an empty object unless a rejection is set.
type fakeConfigAPI struct {
	mu        sync.Mutex
	requests  []recordedRequest
	rejection *rejection
}

type rejection struct {
	status  int
	message string
	html    bool
}

type recordedRequest struct {
	Method string
	Path   string
	Body   map[string]any
}

func (f *fakeConfigAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)

	f.mu.Lock()
	f.requests = append(f.requests, recordedRequest{Method: r.Method, Path: r.URL.Path, Body: body})
	rej := f.rejection
	f.mu.Unlock()

	switch {
	case rej != nil && rej.html:
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(rej.status)
		_, _ = w.Write([]byte("<html><body>Bad gateway</body></html>"))
	case rej != nil:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(rej.status)
		_ = json.NewEncoder(w).Encode(map[string]any{"message": rej.message})
	default:
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{}"))
	}
}

// reject makes every following request fail with the given HTTP status and
// message, until clearReject.
func (f *fakeConfigAPI) reject(status int, message string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rejection = &rejection{status: status, message: message}
}

// rejectWithHTML makes every following request fail with the given HTTP
// status and an HTML page, as a proxy in front of the API would, until
// clearReject.
func (f *fakeConfigAPI) rejectWithHTML(status int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rejection = &rejection{status: status, html: true}
}

func (f *fakeConfigAPI) clearReject() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rejection = nil
}

// requestsSince returns the requests after the first n.
func (f *fakeConfigAPI) requestsSince(n int) []recordedRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]recordedRequest(nil), f.requests[n:]...)
}

func (f *fakeConfigAPI) requestCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.requests)
}

func (f *fakeConfigAPI) lastRequest() recordedRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.requests) == 0 {
		return recordedRequest{}
	}
	return f.requests[len(f.requests)-1]
}
