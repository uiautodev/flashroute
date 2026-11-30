package gateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/uiautodev/flashroute/internal/config"
	"github.com/uiautodev/flashroute/internal/store"
)

func TestTestModelOmitsTemperature(t *testing.T) {
	var body string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"2"}}]}`)
	}))
	defer upstream.Close()

	test, err := NewProviderClient().TestModel(context.Background(), config.Provider{
		ID: "mock", Name: "Mock", BaseURL: upstream.URL + "/v1", APIType: "completions",
	}, "chat")
	if err != nil {
		t.Fatal(err)
	}
	if !test.OK {
		t.Fatalf("model test failed: %+v", test)
	}
	if strings.Contains(body, `"temperature"`) {
		t.Fatalf("model test payload must not set a default temperature: %s", body)
	}
}

func TestGatewayTestOmitsTemperature(t *testing.T) {
	var body string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": "2"}}},
		})
	}))
	defer upstream.Close()

	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.UpsertProvider(config.Provider{
		ID: "mock", Name: "Mock", BaseURL: upstream.URL + "/v1", APIType: "completions", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetProviderModels("mock", []config.Model{{ID: "chat"}}); err != nil {
		t.Fatal(err)
	}

	result := New(st).Test(context.Background(), "mock/chat")
	if !result.OK {
		t.Fatalf("gateway test failed: %+v", result)
	}
	if strings.Contains(body, `"temperature"`) {
		t.Fatalf("gateway test payload must not set a default temperature: %s", body)
	}
}
