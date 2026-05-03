package tryon

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/cloudinary"
	"github.com/google/uuid"
)

const (
	maxResultBytes    = 50 << 20 // 50 MiB
	maxImageBytes     = 10 << 20 // 10 MiB
	submitTimeout     = 30 * time.Second
	streamTimeout     = 5 * time.Minute
	cloudinaryTimeout = 60 * time.Second
)

type Client struct {
	BaseUrl    string
	Cloudinary *cloudinary.Client
}

func NewClient(baseUrl string, cld *cloudinary.Client) *Client {
	return &Client{
		BaseUrl:    strings.TrimRight(baseUrl, "/"),
		Cloudinary: cld,
	}
}

type TryOnRequest struct {
	PersonImageUrl    string
	ClothImageUrl     string
	ClothType         string
	NumInferenceSteps int64
}

type TryOnResponse struct {
	PersonImageUrl  string
	ClothImageUrl   string
	ResultImagePath string
	ProcessingTime  float64
	RawOutput       string
}

func (c *Client) TryOn(ctx context.Context, req *TryOnRequest) (*TryOnResponse, error) {
	if strings.TrimSpace(c.BaseUrl) == "" {
		return nil, fmt.Errorf("tryon base url is empty")
	}
	if strings.TrimSpace(req.PersonImageUrl) == "" {
		return nil, fmt.Errorf("person image url is empty")
	}
	if strings.TrimSpace(req.ClothImageUrl) == "" {
		return nil, fmt.Errorf("cloth image url is empty")
	}
	if c.Cloudinary == nil {
		return nil, fmt.Errorf("cloudinary client is not configured")
	}
	if personU, err := url.Parse(req.PersonImageUrl); err != nil || (personU.Scheme != "http" && personU.Scheme != "https") {
		return nil, fmt.Errorf("invalid person image url: %s", req.PersonImageUrl)
	}
	if clothU, err := url.Parse(req.ClothImageUrl); err != nil || (clothU.Scheme != "http" && clothU.Scheme != "https") {
		return nil, fmt.Errorf("invalid cloth image url: %s", req.ClothImageUrl)
	}

	if req.ClothType == "" {
		req.ClothType = "upper"
	}
	if req.NumInferenceSteps <= 0 {
		req.NumInferenceSteps = 50
	}

	startedAt := time.Now()

	// ---- download + upload person image to Cloudinary ----
	imgDownloadClient := &http.Client{Timeout: 30 * time.Second}

	personBytes, err := downloadImage(ctx, imgDownloadClient, req.PersonImageUrl)
	if err != nil {
		return nil, fmt.Errorf("download person image failed: %w", err)
	}
	personUploadCtx, personCancel := context.WithTimeout(ctx, cloudinaryTimeout)
	defer personCancel()
	personCloudURL, err := c.Cloudinary.Upload(personUploadCtx, personBytes, "vton-inputs", uuid.NewString())
	if err != nil {
		return nil, fmt.Errorf("upload person image to cloudinary failed: %w", err)
	}

	// ---- download + upload cloth image to Cloudinary ----
	clothBytes, err := downloadImage(ctx, imgDownloadClient, req.ClothImageUrl)
	if err != nil {
		return nil, fmt.Errorf("download cloth image failed: %w", err)
	}
	clothUploadCtx, clothCancel := context.WithTimeout(ctx, cloudinaryTimeout)
	defer clothCancel()
	clothCloudURL, err := c.Cloudinary.Upload(clothUploadCtx, clothBytes, "vton-inputs", uuid.NewString())
	if err != nil {
		return nil, fmt.Errorf("upload cloth image to cloudinary failed: %w", err)
	}

	// ---- submit phase ----
	submitPayload := map[string]any{
		"data": []any{
			map[string]string{"path": personCloudURL},
			map[string]string{"path": clothCloudURL},
			req.ClothType,
			req.NumInferenceSteps,
		},
	}
	submitBody, err := json.Marshal(submitPayload)
	if err != nil {
		return nil, fmt.Errorf("marshal submit payload failed: %w", err)
	}
	submitURL := c.BaseUrl + "/call/submit_function"
	submitReq, err := http.NewRequestWithContext(ctx, http.MethodPost, submitURL, bytes.NewReader(submitBody))
	if err != nil {
		return nil, fmt.Errorf("build submit request failed: %w", err)
	}
	submitReq.Header.Set("Content-Type", "application/json")
	submitClient := &http.Client{Timeout: submitTimeout}
	submitResp, err := submitClient.Do(submitReq)
	if err != nil {
		return nil, fmt.Errorf("submit_function request failed: %w", err)
	}
	defer submitResp.Body.Close()
	if submitResp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(submitResp.Body, 4<<10))
		return nil, fmt.Errorf("submit_function failed: status %d, body=%s", submitResp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var submitOut struct {
		EventID string `json:"event_id"`
	}
	if err := json.NewDecoder(submitResp.Body).Decode(&submitOut); err != nil {
		return nil, fmt.Errorf("decode submit_function response failed: %w", err)
	}
	if submitOut.EventID == "" {
		return nil, fmt.Errorf("submit_function returned empty event_id")
	}

	// ---- stream phase ----
	streamURL := c.BaseUrl + "/call/submit_function/" + submitOut.EventID
	streamCtx, streamCancel := context.WithTimeout(ctx, streamTimeout)
	defer streamCancel()
	streamReq, err := http.NewRequestWithContext(streamCtx, http.MethodGet, streamURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build stream request failed: %w", err)
	}
	streamReq.Header.Set("Accept", "text/event-stream")
	streamClient := &http.Client{Timeout: streamTimeout}
	streamResp, err := streamClient.Do(streamReq)
	if err != nil {
		return nil, fmt.Errorf("stream request failed: %w", err)
	}
	defer streamResp.Body.Close()
	if streamResp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(streamResp.Body, 4<<10))
		return nil, fmt.Errorf("stream failed: status %d, body=%s", streamResp.StatusCode, strings.TrimSpace(string(raw)))
	}

	scanner := bufio.NewScanner(streamResp.Body)
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	var currentEvent string
	var completeData string
	var streamErrData string
	done := false
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			currentEvent = ""
			continue
		}
		if after, ok := strings.CutPrefix(line, "event:"); ok {
			currentEvent = strings.TrimSpace(after)
			continue
		}
		if after, ok := strings.CutPrefix(line, "data:"); ok {
			data := strings.TrimSpace(after)
			switch currentEvent {
			case "complete":
				completeData = data
				done = true
			case "heartbeat":
			}
			if done {
				break
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read stream failed: %w", err)
	}
	if streamErrData != "" {
		return nil, fmt.Errorf("gradio stream error: %s", streamErrData)
	}
	if completeData == "" {
		return nil, fmt.Errorf("stream ended without complete event")
	}

	// ---- parse complete payload ----
	var items []json.RawMessage
	if err := json.Unmarshal([]byte(completeData), &items); err != nil {
		return nil, fmt.Errorf("parse complete payload failed: %w, raw=%s", err, completeData)
	}
	if len(items) < 1 {
		return nil, fmt.Errorf("complete payload is empty, raw=%s", completeData)
	}
	var fileData struct {
		Path     string `json:"path"`
		URL      string `json:"url"`
		OrigName string `json:"orig_name"`
	}
	if err := json.Unmarshal(items[0], &fileData); err != nil {
		return nil, fmt.Errorf("parse file data failed: %w, raw=%s", err, string(items[0]))
	}
	var fileURL string
	switch {
	case fileData.Path != "":
		fileURL = c.BaseUrl + "/file=" + fileData.Path
	case fileData.URL != "":
		// Strip the "/call/<fn>" prefix and rebuild against BaseUrl per gradio quirk.
		if idx := strings.Index(fileData.URL, "/file="); idx >= 0 {
			fileURL = c.BaseUrl + fileData.URL[idx:]
		} else {
			fileURL = fileData.URL
		}
	default:
		return nil, fmt.Errorf("no file path/url in result, raw=%s", string(items[0]))
	}

	// ---- download result ----
	resReq, err := http.NewRequestWithContext(ctx, http.MethodGet, fileURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build result request failed: %w", err)
	}
	resResp, err := streamClient.Do(resReq)
	if err != nil {
		return nil, fmt.Errorf("download result image failed: %w", err)
	}
	defer resResp.Body.Close()
	if resResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download result image failed: status %d", resResp.StatusCode)
	}
	resultBytes, err := io.ReadAll(io.LimitReader(resResp.Body, maxResultBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read result body failed: %w", err)
	}
	if len(resultBytes) > maxResultBytes {
		return nil, fmt.Errorf("result image exceeds %d bytes", maxResultBytes)
	}

	// ---- upload to cloudinary ----
	uploadCtx, cancel := context.WithTimeout(ctx, cloudinaryTimeout)
	defer cancel()
	publicURL, err := c.Cloudinary.Upload(uploadCtx, resultBytes, "vton-results", uuid.NewString())
	if err != nil {
		return nil, fmt.Errorf("upload result to cloudinary failed: %w", err)
	}

	return &TryOnResponse{
		PersonImageUrl:  personCloudURL,
		ClothImageUrl:   clothCloudURL,
		ResultImagePath: publicURL,
		ProcessingTime:  time.Since(startedAt).Seconds(),
		RawOutput:       completeData,
	}, nil
}

// downloadImage fetches a remote image and returns its bytes.
// Returns an error if the response is not 2xx, content-type is not image/*,
// or the body exceeds maxImageBytes.
func downloadImage(ctx context.Context, client *http.Client, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "image/") {
		return nil, fmt.Errorf("expected image content-type, got %q", ct)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, int64(maxImageBytes+1)))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if len(data) > maxImageBytes {
		return nil, fmt.Errorf("image exceeds %d bytes", maxImageBytes)
	}
	return data, nil
}
