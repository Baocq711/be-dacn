package cloudinary

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

type Config struct {
	CloudName string
	APIKey    string
	APISecret string
}

type Client struct {
	cld *cloudinary.Cloudinary
}

func NewClient(cfg Config) (*Client, error) {
	cld, err := cloudinary.NewFromParams(cfg.CloudName, cfg.APIKey, cfg.APISecret)
	if err != nil {
		return nil, fmt.Errorf("failed to create cloudinary client: %w", err)
	}
	return &Client{cld: cld}, nil
}

func (c *Client) Upload(ctx context.Context, data []byte, folder string, fileName string) (string, error) {
	resp, err := c.cld.Upload.Upload(ctx, bytes.NewReader(data), uploader.UploadParams{
		Folder:   folder,
		PublicID: fileName,
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload image: %w", err)
	}
	return resp.SecureURL, nil
}

func (c *Client) UploadWithObjectKey(ctx context.Context, data []byte, folder string, fileName string) (string, string, error) {
	resp, err := c.cld.Upload.Upload(ctx, bytes.NewReader(data), uploader.UploadParams{
		Folder:   folder,
		PublicID: fileName,
	})
	if err != nil {
		return "", "", fmt.Errorf("failed to upload image: %w", err)
	}
	return resp.SecureURL, resp.PublicID, nil
}

func (c *Client) Delete(ctx context.Context, url string) error {
	publicID := extractPublicID(url)
	if publicID == "" {
		return fmt.Errorf("invalid cloudinary url: %s", url)
	}
	return c.DeleteByObjectKey(ctx, publicID)
}

func (c *Client) DeleteByObjectKey(ctx context.Context, objectKey string) error {
	if strings.TrimSpace(objectKey) == "" {
		return fmt.Errorf("invalid cloudinary object key")
	}
	_, err := c.cld.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID: objectKey,
	})
	if err != nil {
		return fmt.Errorf("failed to delete image: %w", err)
	}
	return nil
}

// extractPublicID extracts the public ID from a Cloudinary URL.
// Example: https://res.cloudinary.com/xxx/image/upload/v123/folder/file.jpg → folder/file
func extractPublicID(url string) string {
	_, after, ok := strings.Cut(url, "/upload/")
	if !ok {
		return ""
	}
	path := after
	// Remove version prefix (v123456789/)
	if strings.HasPrefix(path, "v") {
		if slashIdx := strings.Index(path, "/"); slashIdx != -1 {
			path = path[slashIdx+1:]
		}
	}
	// Remove file extension
	if dotIdx := strings.LastIndex(path, "."); dotIdx != -1 {
		path = path[:dotIdx]
	}
	return path
}
