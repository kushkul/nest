package xapi

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestFetchPostAuthorProfile(t *testing.T) {
	cases := []struct {
		name       string
		include    bool
		wantName   string
		wantHandle string
	}{
		{name: "disabled"},
		{name: "enabled", include: true, wantName: "Example Author", wantHandle: "@example"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := NewClient("test-token", tc.include)
			client.http.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				query := req.URL.Query()
				if query.Has("expansions") != tc.include || query.Has("user.fields") != tc.include {
					t.Fatalf("unexpected author parameters: %v", query)
				}
				if tc.include && (query.Get("expansions") != "author_id" || query.Get("user.fields") != "name,username") {
					t.Fatalf("incorrect author profile parameters: %v", query)
				}
				body := `{"data":{"id":"123","text":"Example post","author_id":"456","public_metrics":{"like_count":42}},
					"includes":{"users":[{"id":"456","name":"Example Author","username":"example"}]}}`
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})

			post, err := client.FetchPost(context.Background(), "123")
			if err != nil {
				t.Fatal(err)
			}
			if post.AuthorName != tc.wantName || post.AuthorHandle != tc.wantHandle {
				t.Fatalf("unexpected author name %q and handle %q", post.AuthorName, post.AuthorHandle)
			}
			if post.Content != "Example post" || post.LikesCount != 42 {
				t.Fatalf("unexpected post content %q and likes %d", post.Content, post.LikesCount)
			}
		})
	}
}
