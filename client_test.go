package z2ip

import (
    "context"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestClient(t *testing.T) {
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Header.Get("X-API-Key") != "test-key" { w.WriteHeader(401); return }
        if r.URL.Path != "/resources/dynamic/ip-lists" { t.Errorf("unexpected path %s", r.URL.Path) }
        w.Write([]byte(`{"whitelist":[],"blacklist":[]}`))
    }))
    defer server.Close()
    client := NewClient("test-key")
    client.BaseURL = server.URL
    result, err := client.ListIpRules(context.Background())
    if err != nil || result["whitelist"] == nil { t.Fatalf("result=%v err=%v", result, err) }
    client.APIKey = "wrong"
    if _, err := client.ListIpRules(context.Background()); err == nil { t.Fatal("expected error") }
}
