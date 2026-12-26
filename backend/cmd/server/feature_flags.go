package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type featureFlags struct {
	XFetchAuthorProfile       bool `json:"x_fetch_author_profile"`
	ExternalPostSummarization bool `json:"external_post_summarization"`
	ExternalPostTagging       bool `json:"external_post_tagging"`
}

func loadFeatureFlags(path string) (featureFlags, error) {
	var flags featureFlags
	useDefaultPath := path == ""
	if useDefaultPath {
		path = "feature-flags.json"
	}

	data, err := os.ReadFile(path)
	if useDefaultPath && errors.Is(err, os.ErrNotExist) {
		return flags, nil
	}
	if err != nil {
		return flags, err
	}
	if err := json.Unmarshal(data, &flags); err != nil {
		return featureFlags{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return flags, nil
}
