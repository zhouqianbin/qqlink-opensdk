package opensdk

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLanguageFromContext(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ctx  context.Context
		want string
	}{
		{name: "nil", ctx: nil, want: ""},
		{name: "empty", ctx: context.Background(), want: ""},
		{name: "string", ctx: context.WithValue(context.Background(), "lang", "zh-CN"), want: "zh-CN"},
		{name: "trim", ctx: context.WithValue(context.Background(), "lang", "  en-US  "), want: "en-US"},
		{name: "non-string", ctx: context.WithValue(context.Background(), "lang", 1), want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := languageFromContext(tt.ctx); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCallSetsAcceptLanguageFromContext(t *testing.T) {
	t.Parallel()

	var gotLang string
	client := newLangTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotLang = r.Header.Get("Accept-Language")
		writeOK(w)
	})

	ctx := context.WithValue(context.Background(), "lang", "zh-CN")
	if err := client.call(ctx, "/open/pay/query", PayQueryRequest{OrderNo: "O1"}, &PayQueryResult{}); err != nil {
		t.Fatal(err)
	}
	if gotLang != "zh-CN" {
		t.Fatalf("Accept-Language=%q, want zh-CN", gotLang)
	}

	gotLang = "sentinel"
	if err := client.call(context.Background(), "/open/pay/query", PayQueryRequest{OrderNo: "O1"}, &PayQueryResult{}); err != nil {
		t.Fatal(err)
	}
	if gotLang != "" {
		t.Fatalf("未传 lang 时不应设置 Accept-Language, got %q", gotLang)
	}
}

func TestCallAcceptLanguageDoesNotAffectSignatureBody(t *testing.T) {
	t.Parallel()

	var body []byte
	client := newLangTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ = io.ReadAll(r.Body)
		writeOK(w)
	})

	in := PayQueryRequest{OrderNo: "O1"}
	ctx := context.WithValue(context.Background(), "lang", "en-US")
	if err := client.call(ctx, "/open/pay/query", in, &PayQueryResult{}); err != nil {
		t.Fatal(err)
	}
	want, _ := json.Marshal(in)
	if string(body) != string(want) {
		t.Fatalf("语言头不应改 body: got %s want %s", body, want)
	}
}

func newLangTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	client, err := New(Config{
		BaseURL:           srv.URL,
		AppKey:            "oa_test",
		AppSecret:         "os_test",
		InsecureAllowHTTP: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func writeOK(w http.ResponseWriter) {
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ErrCode": 0,
		"ErrMsg":  "OK",
		"ResData": map[string]any{},
	})
}
