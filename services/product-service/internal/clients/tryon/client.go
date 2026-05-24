package tryon

import (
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
	maxImageBytes     = 10 << 20
	tryOnTimeout      = 10 * time.Minute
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
	PersonImageUrl     string
	ClothImageUrl      string
	GarmentDescription string
	IsChecked          bool
	IsCheckedCrop      bool
	DenoiseSteps       int64
	Seed               int64
}

type TryOnResponse struct {
	PersonImageUrl string
	ClothImageUrl  string
	ResultImageUrl string
	MaskImageUrl   string
	ProcessingTime float64
	RawOutput      string
}

type tryOnRequestBody struct {
	HumanImgUrl   string `json:"human_img_url"`
	GarmentImgUrl string `json:"garment_img_url"`
	GarmentDes    string `json:"garment_des"`
	IsChecked     bool   `json:"is_checked"`
	IsCheckedCrop bool   `json:"is_checked_crop"`
	DenoiseSteps  int64  `json:"denoise_steps"`
	Seed          int64  `json:"seed"`
}

type tryOnResponseBody struct {
	Status string `json:"status"`
	Detail string `json:"detail"`
	Data   struct {
		OutputImageURL string  `json:"output_image_url"`
		MaskedImageURL string  `json:"masked_image_url"`
		ProcessingTime float64 `json:"processing_time"`
	} `json:"data"`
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
	if strings.TrimSpace(req.GarmentDescription) == "" {
		return nil, fmt.Errorf("garment description is empty")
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

	startedAt := time.Now()

	imgDownloadClient := &http.Client{Timeout: 30 * time.Second}

	personBytes, err := downloadImage(ctx, imgDownloadClient, req.PersonImageUrl)
	if err != nil {
		return nil, fmt.Errorf("download person image failed: %w", err)
	}
	personUploadCtx, personCancel := context.WithTimeout(ctx, cloudinaryTimeout)
	defer personCancel()
	personCloudURL, err := c.Cloudinary.Upload(personUploadCtx, personBytes, "dacn/tryon/persons", uuid.NewString())
	if err != nil {
		return nil, fmt.Errorf("upload person image to cloudinary failed: %w", err)
	}

	clothBytes, err := downloadImage(ctx, imgDownloadClient, req.ClothImageUrl)
	if err != nil {
		return nil, fmt.Errorf("download cloth image failed: %w", err)
	}
	clothUploadCtx, clothCancel := context.WithTimeout(ctx, cloudinaryTimeout)
	defer clothCancel()
	clothCloudURL, err := c.Cloudinary.Upload(clothUploadCtx, clothBytes, "dacn/tryon/cloths", uuid.NewString())
	if err != nil {
		return nil, fmt.Errorf("upload cloth image to cloudinary failed: %w", err)
	}

	reqBody, err := json.Marshal(tryOnRequestBody{
		HumanImgUrl:   personCloudURL,
		GarmentImgUrl: clothCloudURL,
		GarmentDes:    req.GarmentDescription,
		IsChecked:     req.IsChecked,
		IsCheckedCrop: req.IsCheckedCrop,
		DenoiseSteps:  req.DenoiseSteps,
		Seed:          req.Seed,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal tryon payload failed: %w", err)
	}

	tryonCtx, tryonCancel := context.WithTimeout(ctx, tryOnTimeout)
	defer tryonCancel()
	httpReq, err := http.NewRequestWithContext(tryonCtx, http.MethodPost, c.BaseUrl+"/api/tryon", bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("build tryon request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpClient := &http.Client{Timeout: tryOnTimeout}
	httpResp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("tryon request failed: %w", err)
	}
	defer httpResp.Body.Close()

	respBytes, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("read tryon response failed: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tryon failed: status %d, body=%s", httpResp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var parsed tryOnResponseBody
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("parse tryon response failed: %w, raw=%s", err, string(respBytes))
	}
	if parsed.Status != "success" {
		return nil, fmt.Errorf("tryon status not success, raw=%s", string(respBytes))
	}
	if strings.TrimSpace(parsed.Data.OutputImageURL) == "" {
		return nil, fmt.Errorf("tryon response missing output_image_url, raw=%s", string(respBytes))
	}
	if strings.TrimSpace(parsed.Data.MaskedImageURL) == "" {
		return nil, fmt.Errorf("tryon response missing masked_image_url, raw=%s", string(respBytes))
	}

	return &TryOnResponse{
		PersonImageUrl: personCloudURL,
		ClothImageUrl:  clothCloudURL,
		ResultImageUrl: parsed.Data.OutputImageURL,
		MaskImageUrl:   parsed.Data.MaskedImageURL,
		ProcessingTime: time.Since(startedAt).Seconds(),
		RawOutput:      string(respBytes),
	}, nil
}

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
