package xapi

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"nest-backend/internal/models"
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
				wantExpansions := "referenced_posts"
				if tc.include {
					wantExpansions += ",author_id"
				}
				if query.Get("expansions") != wantExpansions || query.Has("user.fields") != tc.include ||
					(tc.include && query.Get("user.fields") != "name,username") {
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

func TestFetchPostAttachments(t *testing.T) {
	client := NewClient("test-token", false)
	var downloads []string
	mediaLookups := 0
	client.http.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		var body string
		switch req.URL.Host + req.URL.Path {
		case "api.x.com/2/tweets/123":
			body = `{
				"data":{"id":"123","text":"Example","public_metrics":{"like_count":0},
					"attachments":{"media_keys":["3_1","7_8","3_2","16_9","3_3","3_4"],"poll_ids":["1"]},
					"referenced_posts":[{"type":"quoted","id":"456"},{"type":"replied_to","id":"789"}],
					"entities":{"urls":[{"expanded_url":"https://example.org/page"},
						{"expanded_url":"https://x.com/i/article/321"},
						{"expanded_url":"https://x.com/i/broadcasts/abc"},
						{"expanded_url":"https://x.com/i/spaces/abc"},
						{"expanded_url":"https://x.com/author/status/456"}]}},
				"includes":{"posts":[{"id":"456","text":"Quoted text"},{"id":"789","text":"Reply parent"}]}
			}`
		case "api.x.com/2/media":
			mediaLookups++
			if got := req.URL.Query().Get("media_keys"); got != "3_1,3_2,3_3" {
				t.Fatalf("unexpected media lookup: %q", got)
			}
			body = `{"data":[
				{"media_key":"3_2","type":"photo","url":"https://pbs.twimg.com/media/two.jpg"},
				{"media_key":"3_1","type":"photo","alt_text":"Photo one","url":"https://pbs.twimg.com/media/one.jpg"},
				{"media_key":"3_3","type":"photo","url":"https://pbs.twimg.com/media/three.jpg"},
				{"media_key":"3_4","type":"photo","url":"https://pbs.twimg.com/media/four.jpg"}]}`
		case "pbs.twimg.com/media/one.jpg", "pbs.twimg.com/media/two.jpg", "pbs.twimg.com/media/three.jpg":
			if req.Header.Get("Authorization") != "" {
				t.Fatal("sent X credentials to image host")
			}
			downloads = append(downloads, req.URL.Path)
			body = "\xff\xd8\xff"
		default:
			t.Fatalf("unexpected request: %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})

	post, err := client.FetchPost(context.Background(), "123")
	if err != nil {
		t.Fatal(err)
	}
	want := []models.PostAttachment{
		{Kind: "quote", URL: "https://x.com/i/web/status/456", Text: "Quoted text"},
		{Kind: "more_photos", URL: "https://x.com/i/web/status/123"},
		{Kind: "link", URL: "https://example.org/page"},
		{Kind: "article", URL: "https://x.com/i/article/321"},
		{Kind: "broadcast", URL: "https://x.com/i/broadcasts/abc"},
		{Kind: "video", URL: "https://x.com/i/web/status/123", Text: "An additional video is attached to this post."},
	}
	if !slices.Equal(post.Attachments, want) {
		t.Fatalf("got attachments %+v, want %+v", post.Attachments, want)
	}
	if len(downloads) != 3 || mediaLookups != 1 || len(post.Photos) != 3 {
		t.Fatalf("got %d downloads, %d lookups, and %d photos", len(downloads), mediaLookups, len(post.Photos))
	}
	for i, key := range []string{"3_1", "3_2", "3_3"} {
		photo := post.Photos[i]
		if photo.Position != i+1 || photo.MediaKey != key || photo.ContentType != "image/jpeg" || string(photo.Data) != "\xff\xd8\xff" {
			t.Errorf("unexpected photo for %s: %+v", key, photo)
		}
	}
	root := t.TempDir()
	files, err := SaveLocalImages(root, post.XID, post.Photos)
	if err != nil || len(files) != 3 {
		t.Fatalf("got %d image paths, error: %v", len(files), err)
	}
	if files[0].AltText != "Photo one" {
		t.Fatal("photo alt text was not retained")
	}
	for i, key := range []string{"3_1", "3_2", "3_3"} {
		wantPath := "x/123/" + key + ".jpg"
		if files[i].Path != wantPath {
			t.Errorf("got path %q, want %q", files[i].Path, wantPath)
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(files[i].Path)))
		if err != nil || string(data) != "\xff\xd8\xff" {
			t.Errorf("saved photo %s: %q, %v", key, data, err)
		}
	}
}

func TestFetchPostUsesLinksWithoutMediaLookups(t *testing.T) {
	client := NewClient("test-token", false)
	client.http.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path != "/2/tweets/123" {
			t.Fatalf("unexpected extra request: %s", req.URL)
		}
		body := `{"data":{"id":"123","text":"Example","public_metrics":{"like_count":0},
			"article_title":{"title":"Example article"},
			"attachments":{"media_keys":["13_8","16_9"]},
			"note_post":{"text":"Full post","entities":{"urls":[
				{"expanded_url":"https://x.com/author/status/123/video/1","media_key":"13_8"},
				{"expanded_url":"https://example.org/long-post-link"}]}}}}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	post, err := client.FetchPost(context.Background(), "123")
	if err != nil {
		t.Fatal(err)
	}
	want := []models.PostAttachment{
		{Kind: "video", URL: "https://x.com/author/status/123/video/1"},
		{Kind: "link", URL: "https://example.org/long-post-link"},
		{Kind: "article", URL: "https://x.com/i/web/status/123"},
	}
	if !slices.Equal(post.Attachments, want) || post.Content != "Full post" {
		t.Fatalf("unexpected attachments %+v or content %q", post.Attachments, post.Content)
	}
}

func TestFetchPhotoOnlyPostUsesMediaExpansion(t *testing.T) {
	client := NewClient("test-token", false)
	var expanded bool
	client.http.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		const post = `"data":{"id":"123","text":"Example","public_metrics":{"like_count":0},"attachments":{"media_keys":["3_1"]}}`
		var body string
		switch req.URL.Host + req.URL.Path {
		case "api.x.com/2/tweets/123":
			switch req.URL.Query().Get("expansions") {
			case "referenced_posts":
				body = "{" + post + "}"
			case "attachments.media_keys":
				expanded = true
				body = "{" + post + `,"includes":{"media":[{"media_key":"3_1","type":"photo","url":"https://pbs.twimg.com/media/example.jpg"}]}}`
			default:
				t.Fatalf("unexpected query: %v", req.URL.Query())
			}
		case "pbs.twimg.com/media/example.jpg":
			body = "\xff\xd8\xff"
		default:
			t.Fatalf("unexpected request: %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	post, err := client.FetchPost(context.Background(), "123")
	if err != nil {
		t.Fatal(err)
	}
	if !expanded || len(post.Photos) != 1 || len(post.Attachments) != 0 {
		t.Fatalf("expanded=%t photos=%d attachments=%+v", expanded, len(post.Photos), post.Attachments)
	}
}

func TestFetchThreadFollowsAuthorReplyChainWithinBudget(t *testing.T) {
	client := NewClient("fake-token", false)
	var searches int
	client.http.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		var body string
		switch req.URL.Path {
		case "/2/tweets/200":
			body = `{"data":{"id":"200","author_id":"1","conversation_id":"100","text":"Selected","referenced_tweets":[{"type":"replied_to","id":"100"}]}}`
		case "/2/tweets/search/all":
			searches++
			query := req.URL.Query()
			if query.Get("query") != "conversation_id:100 from:1" || query.Get("max_results") != "10" ||
				query.Has("expansions") {
				t.Fatalf("unexpected search parameters %v", query)
			}
			switch searches {
			case 1:
				if query.Has("next_token") {
					t.Fatalf("unexpected initial cursor: %v", query)
				}
				body = `{"data":[
					{"id":"400","author_id":"1","conversation_id":"100","text":"Off-topic author reply","referenced_tweets":[{"type":"replied_to","id":"350"}],"in_reply_to_user_id":"2"},
					{"id":"350","author_id":"2","conversation_id":"100","text":"Different author","referenced_tweets":[{"type":"replied_to","id":"200"}]},
					{"id":"300","author_id":"1","conversation_id":"100","text":"End","attachments":{"media_keys":["3_12"]},"referenced_tweets":[{"type":"replied_to","id":"200"},{"type":"quoted","id":"75"}]}
				],"meta":{"next_token":"second"}}`
			case 2:
				if query.Get("next_token") != "second" {
					t.Fatalf("second page missing its cursor: %v", query)
				}
				body = `{"data":[{"id":"100","author_id":"1","conversation_id":"100","text":"Root"}],"meta":{"next_token":"third"}}`
			default:
				t.Fatal("exceeded thread lookup budget")
			}
		default:
			t.Fatalf("unexpected request: %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})

	thread, err := client.FetchThread(context.Background(), "200")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, post := range thread.Posts {
		ids = append(ids, post.ID)
	}
	if !slices.Equal(ids, []string{"100", "200", "300"}) || thread.Kind != "thread" ||
		thread.XID != "100" || thread.SelectedPost != "200" || !thread.ThreadPartial || searches != 2 {
		t.Fatalf("unexpected thread %+v with %d searches", thread, searches)
	}
	attachments := thread.Posts[2].Attachments
	if len(attachments) != 2 || attachments[0].Kind != "quote" || attachments[0].Text != "" || attachments[1].Kind != "photo_link" {
		t.Fatalf("unexpected local link attachments: %+v", attachments)
	}
}
