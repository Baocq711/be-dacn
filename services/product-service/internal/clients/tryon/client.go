package tryon

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type Client struct {
	BaseURL string
}

func NewClient(baseURL string) *Client {
	return &Client{BaseURL: strings.TrimRight(baseURL, "/")}
}

type TryOnRequest struct {
	PersonImageURL     string
	ClothImageURL      string
	ClothType          string
	NumInferenceSteps  int
}

type TryOnResponse struct {
	ResultImagePath string
	ProcessingTime  float64
	RawOutput       string
}

func resolvePythonCommand() (string, []string, error) {
	candidates := []string{"python3", "python", "py"}
	for _, candidate := range candidates {
		if _, err := exec.LookPath(candidate); err == nil {
			if candidate == "py" {
				return candidate, []string{"-3"}, nil
			}
			return candidate, nil, nil
		}
	}
	return "", nil, fmt.Errorf("python executable not found (tried: python3, python, py)")
}

func (c *Client) TryOn(ctx context.Context, req *TryOnRequest) (*TryOnResponse, error) {
	if strings.TrimSpace(c.BaseURL) == "" {
		return nil, fmt.Errorf("tryon base url is empty")
	}
	if strings.TrimSpace(req.PersonImageURL) == "" {
		return nil, fmt.Errorf("person image path is empty")
	}
	if strings.TrimSpace(req.ClothImageURL) == "" {
		return nil, fmt.Errorf("cloth image path is empty")
	}

	if req.ClothType == "" {
		req.ClothType = "upper"
	}
	if req.NumInferenceSteps <= 0 {
		req.NumInferenceSteps = 50
	}

	pythonCmd, pythonPrefixArgs, err := resolvePythonCommand()
	if err != nil {
		return nil, err
	}

	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		return nil, fmt.Errorf("cannot resolve current file path")
	}
	scriptPath := filepath.Join(filepath.Dir(currentFile), "scripts", "predict.py")

	args := append([]string{}, pythonPrefixArgs...)
	args = append(args,
		scriptPath,
		"--base-url", c.BaseURL,
		"--person-image", req.PersonImageURL,
		"--cloth-image", req.ClothImageURL,
		"--cloth-type", req.ClothType,
		"--num-inference-steps", fmt.Sprintf("%d", req.NumInferenceSteps),
	)

	cmd := exec.CommandContext(ctx, pythonCmd, args...)
	stdout, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("python predict failed: %s (base_url=%q, person=%q, cloth=%q)", strings.TrimSpace(string(exitErr.Stderr)), c.BaseURL, req.PersonImageURL, req.ClothImageURL)
		}
		return nil, fmt.Errorf("run python predict failed: %w", err)
	}

	var pyResp struct {
		ResultImagePath string  `json:"result_image_path"`
		ProcessingTime  float64 `json:"processing_time"`
		RawOutput       string  `json:"raw_output"`
	}
	if err := json.Unmarshal(stdout, &pyResp); err != nil {
		return nil, fmt.Errorf("parse python output failed: %w, raw=%s", err, strings.TrimSpace(string(stdout)))
	}

	if pyResp.ResultImagePath == "" {
		return nil, fmt.Errorf("python output missing result_image_path, raw=%s", strings.TrimSpace(string(stdout)))
	}

	return &TryOnResponse{
		ResultImagePath: pyResp.ResultImagePath,
		ProcessingTime:  pyResp.ProcessingTime,
		RawOutput:       pyResp.RawOutput,
	}, nil
}