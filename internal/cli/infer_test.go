package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Sao-Ali/vetch/internal/workload"
)

func TestSendInference(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/infer" {
			t.Errorf("unexpected gateway request: %s %s", request.Method, request.URL.Path)
		}
		var input workload.Request
		if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		if input.Model != "Qwen/Qwen3-0.6B" || input.Prompt != "hello" || input.MaxTokens != 32 {
			t.Errorf("unexpected inference request: %+v", input)
		}
		workload.Write(writer, http.StatusOK, workload.Result{
			ID: input.ID, Model: input.Model, Text: "Hello!", BackendID: "default/local-inference",
			WorkerID: "worker-0", Device: "CPU", OutputTokens: 2,
		})
	}))
	defer server.Close()
	result, err := sendInference(t.Context(), server.URL, "Qwen/Qwen3-0.6B", "hello", 32, 0, server.Client())
	if err == nil || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("expected timeout validation error, got %v", err)
	}
	result, err = sendInference(t.Context(), server.URL, "Qwen/Qwen3-0.6B", "hello", 32, time.Minute, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if result.Text != "Hello!" || result.BackendID != "default/local-inference" {
		t.Fatalf("unexpected inference result: %+v", result)
	}
}

func TestSendInferenceDoesNotRetryAmbiguousFailure(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requests++
		workload.Fail(writer, http.StatusBadGateway, "backend_error", "execution outcome unknown")
	}))
	defer server.Close()
	_, err := sendInference(t.Context(), server.URL, "model", "hello", 16, time.Minute, server.Client())
	if err == nil || !strings.Contains(err.Error(), "backend_error") || requests != 1 {
		t.Fatalf("error = %v; requests = %d", err, requests)
	}
}

func TestSendInferenceDoesNotFollowRedirect(t *testing.T) {
	forwarded := 0
	target := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		forwarded++
		writer.WriteHeader(http.StatusOK)
	}))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, target.URL+"/infer", http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()
	_, err := sendInference(t.Context(), redirect.URL, "model", "hello", 16, time.Minute, redirect.Client())
	if err == nil || forwarded != 0 {
		t.Fatalf("redirect error = %v; forwarded requests = %d", err, forwarded)
	}
}
