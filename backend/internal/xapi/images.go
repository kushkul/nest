package xapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"nest-backend/internal/models"
)

const (
	maxImagesPerPost = 3
	maxImageBytes    = 10 << 20
)

type photoMetadata struct {
	Key     string `json:"media_key"`
	Type    string `json:"type"`
	URL     string `json:"url"`
	AltText string `json:"alt_text"`
}

func (c *Client) downloadImages(ctx context.Context, id string, keys []string, photoOnly bool) []models.ImportedImage {
	if len(keys) == 0 {
		return nil
	}

	fields := url.Values{"media.fields": {"alt_text,media_key,type,url"}}
	endpoint := "/2/media"
	if photoOnly {
		// Some apps can expand post media but receive 403 from standalone media lookup.
		endpoint = "/2/tweets/" + url.PathEscape(id)
		fields.Set("expansions", "attachments.media_keys")
	} else {
		// A post expansion would also bill media such as videos and GIFs.
		fields.Set("media_keys", strings.Join(keys, ","))
	}
	resp, err := c.get(ctx, endpoint, fields)
	if err != nil {
		slog.Warn("X image lookup failed", "post_id", id, "error", err)
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		slog.Warn("X image lookup failed", "post_id", id, "endpoint", endpoint, "status", resp.StatusCode)
		return nil
	}
	var result struct {
		Data     json.RawMessage `json:"data"`
		Includes struct {
			Media []photoMetadata `json:"media"`
		} `json:"includes"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		slog.Warn("X image lookup failed", "post_id", id, "error", err)
		return nil
	}

	mediaItems := result.Includes.Media
	if !photoOnly && len(result.Data) != 0 {
		if err := json.Unmarshal(result.Data, &mediaItems); err != nil {
			slog.Warn("X image lookup failed", "post_id", id, "error", err)
			return nil
		}
	}
	byKey := make(map[string]photoMetadata, len(mediaItems))
	for _, media := range mediaItems {
		if media.Type == "photo" {
			byKey[media.Key] = media
		}
	}
	var images []models.ImportedImage
	for i, key := range keys {
		media, ok := byKey[key]
		if !ok {
			slog.Warn("X image lookup did not return photo metadata", "post_id", id, "media_key", key)
			continue
		}
		image, err := c.downloadImage(ctx, media)
		if err != nil {
			slog.Warn("X image download failed", "post_id", id, "media_key", key, "error", err)
			continue
		}
		image.Position = i + 1
		images = append(images, image)
	}
	return images
}

func (c *Client) downloadImage(ctx context.Context, media photoMetadata) (models.ImportedImage, error) {
	link := firstWebURL(media.URL)
	if link == nil || link.Scheme != "https" || !strings.EqualFold(link.Host, "pbs.twimg.com") || !strings.HasPrefix(link.Path, "/media/") {
		return models.ImportedImage{}, fmt.Errorf("unexpected X photo URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link.String(), nil)
	if err != nil {
		return models.ImportedImage{}, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return models.ImportedImage{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return models.ImportedImage{}, fmt.Errorf("photo returned HTTP %d", resp.StatusCode)
	}
	image, err := readImage(resp.Body)
	if err != nil {
		return models.ImportedImage{}, err
	}
	image.MediaKey = media.Key
	image.AltText = strings.ReplaceAll(media.AltText, "\x00", "")
	return image, nil
}

func readImage(r io.Reader) (models.ImportedImage, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxImageBytes+1))
	if err != nil {
		return models.ImportedImage{}, err
	}
	if len(data) > maxImageBytes {
		return models.ImportedImage{}, fmt.Errorf("photo exceeds download size limit")
	}
	contentType := http.DetectContentType(data)
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
		return models.ImportedImage{ImageFile: models.ImageFile{ContentType: contentType}, Data: data}, nil
	default:
		return models.ImportedImage{}, fmt.Errorf("unsupported photo format")
	}
}
