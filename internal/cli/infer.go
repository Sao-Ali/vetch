package cli

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/Sao-Ali/vetch/internal/workload"
	"github.com/spf13/cobra"
)

func inferCmd() *cobra.Command {
	var model, prompt, promptFile, gatewayURL, output string
	var maxTokens int
	var timeout time.Duration
	cmd := &cobra.Command{
		Use: "infer", Short: "Send one inference request through the gateway", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if prompt != "" && promptFile != "" {
				return fmt.Errorf("use either --prompt or --prompt-file")
			}
			if promptFile != "" {
				file, err := os.Open(promptFile)
				if err != nil {
					return fmt.Errorf("read prompt file: %w", err)
				}
				content, err := io.ReadAll(io.LimitReader(file, 65537))
				_ = file.Close()
				if err != nil {
					return fmt.Errorf("read prompt file: %w", err)
				}
				prompt = string(content)
			}
			if timeout <= 0 || timeout > 2*time.Minute {
				return fmt.Errorf("--timeout must be between 1ns and 2m")
			}
			if output != "text" && output != "json" {
				return fmt.Errorf("--output must be text or json")
			}
			result, err := sendInference(cmd.Context(), gatewayURL, model, prompt, maxTokens, timeout, nil)
			if err != nil {
				return err
			}
			if output == "json" {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s\n\nBackend: %s  Worker: %s  Device: %s  Tokens: %d/%d  Duration: %dms\n",
				result.Text, result.BackendID, result.WorkerID, result.Device, result.PromptTokens, result.OutputTokens, result.DurationMS)
			return err
		},
	}
	cmd.Flags().StringVar(&model, "model", "", "Exact model identifier served by the cluster")
	cmd.Flags().StringVar(&prompt, "prompt", "", "Prompt text")
	cmd.Flags().StringVar(&promptFile, "prompt-file", "", "Read prompt from a file")
	cmd.Flags().StringVar(&gatewayURL, "gateway-url", "http://127.0.0.1:8082", "Trusted gateway URL (local port-forward by default)")
	cmd.Flags().IntVar(&maxTokens, "max-tokens", 64, "Maximum generated tokens (1-128)")
	cmd.Flags().DurationVar(&timeout, "timeout", 2*time.Minute, "Request deadline (at most 2m)")
	cmd.Flags().StringVar(&output, "output", "text", "Output format: text or json")
	_ = cmd.MarkFlagRequired("model")
	return cmd
}

func sendInference(ctx context.Context, gatewayURL, model, prompt string, maxTokens int, timeout time.Duration, httpClient *http.Client) (workload.Result, error) {
	var result workload.Result
	parsed, err := url.Parse(gatewayURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || (parsed.Path != "" && parsed.Path != "/") {
		return result, fmt.Errorf("--gateway-url must be an HTTP(S) origin without a path or credentials")
	}
	if timeout <= 0 || timeout > 2*time.Minute {
		return result, fmt.Errorf("timeout must be within two minutes")
	}
	var randomID [16]byte
	if _, err := rand.Read(randomID[:]); err != nil {
		return result, fmt.Errorf("create request ID: %w", err)
	}
	input := workload.Request{ID: hex.EncodeToString(randomID[:]), Model: model, Prompt: prompt,
		MaxTokens: maxTokens, Deadline: time.Now().Add(timeout)}
	if err := input.Validate(); err != nil {
		return result, err
	}
	data, err := json.Marshal(input)
	if err != nil {
		return result, fmt.Errorf("encode inference request: %w", err)
	}
	ctx, cancel := context.WithDeadline(ctx, input.Deadline)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(gatewayURL, "/")+"/infer", bytes.NewReader(data))
	if err != nil {
		return result, fmt.Errorf("prepare inference request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	noRedirect := *httpClient
	noRedirect.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	response, err := noRedirect.Do(request)
	if err != nil {
		return result, fmt.Errorf("gateway request failed; execution outcome may be unknown: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	content, err := io.ReadAll(io.LimitReader(response.Body, workload.MaxBodyBytes+1))
	if err != nil {
		return result, fmt.Errorf("read gateway response: %w", err)
	}
	if len(content) > workload.MaxBodyBytes {
		return result, fmt.Errorf("gateway response exceeds size limit")
	}
	if response.StatusCode != http.StatusOK {
		var failure workload.Failure
		if json.Unmarshal(content, &failure) == nil && failure.Code != "" {
			return result, fmt.Errorf("gateway HTTP %d %s: %s", response.StatusCode, failure.Code, failure.Message)
		}
		return result, fmt.Errorf("gateway HTTP %d: invalid error response", response.StatusCode)
	}
	if err := json.Unmarshal(content, &result); err != nil {
		return result, fmt.Errorf("decode gateway response: %w", err)
	}
	if result.ID != input.ID || result.Model != input.Model {
		return result, fmt.Errorf("gateway response identity does not match request")
	}
	return result, nil
}
