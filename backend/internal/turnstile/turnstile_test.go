package turnstile

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVerify(t *testing.T) {
	var gotForm map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotForm = map[string]string{"secret": r.Form.Get("secret"), "response": r.Form.Get("response"), "remoteip": r.Form.Get("remoteip")}
		if r.Form.Get("response") == "good" {
			_, _ = w.Write([]byte(`{"success":true}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":false,"error-codes":["invalid-input-response"]}`))
	}))
	defer srv.Close()

	c := New("secret-key")
	c.url = srv.URL
	ctx := context.Background()

	if ok, err := c.Verify(ctx, "good", "203.0.113.1"); !ok || err != nil {
		t.Errorf("good token: ok=%v err=%v", ok, err)
	}
	if gotForm["secret"] != "secret-key" || gotForm["remoteip"] != "203.0.113.1" {
		t.Errorf("form = %v", gotForm)
	}
	if ok, err := c.Verify(ctx, "bad", ""); ok || err != nil {
		t.Errorf("bad token: ok=%v err=%v", ok, err)
	}
	if ok, _ := c.Verify(ctx, "", ""); ok {
		t.Error("empty token must fail without calling the API")
	}

	srv.Close()
	if _, err := c.Verify(ctx, "good", ""); err == nil {
		t.Error("network error must be returned")
	}
}
