// Copyright 2026 Timothy Olsen
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type PretalxClient struct {
	httpClient *http.Client
}

func NewPretalxClient(client *http.Client) *PretalxClient {
	if client == nil {
		client = http.DefaultClient
	}

	return &PretalxClient{
		httpClient: client,
	}
}

func (c *PretalxClient) ScheduleChanged(
	ctx context.Context,
	feedURL string,
	lastModified *time.Time,
) (bool, time.Time, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		feedURL,
		nil,
	)
	if err != nil {
		return false, time.Time{}, fmt.Errorf("create feed request: %w", err)
	}

	req.Header.Set("Accept", "application/atom+xml")

	if lastModified != nil {
		req.Header.Set(
			"If-Modified-Since",
			lastModified.UTC().Format(http.TimeFormat),
		)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, time.Time{}, fmt.Errorf("GET %s: %w", feedURL, err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNotModified:
		_, _ = io.Copy(io.Discard, resp.Body)
		return false, time.Time{}, nil

	case http.StatusOK:
		_, err := io.Copy(io.Discard, resp.Body)
		if err != nil {
			return false, time.Time{}, fmt.Errorf("read feed body: %w", err)
		}

		value := resp.Header.Get("Last-Modified")
		if value == "" {
			return false, time.Time{},
				fmt.Errorf("GET %s: response has no Last-Modified", feedURL)
		}

		modified, err := http.ParseTime(value)
		if err != nil {
			return false, time.Time{},
				fmt.Errorf("parse Last-Modified %q: %w", value, err)
		}

		return true, modified, nil

	default:
		_, _ = io.Copy(io.Discard, resp.Body)

		return false, time.Time{},
			fmt.Errorf("GET %s: unexpected status %s", feedURL, resp.Status)
	}
}

func (c *PretalxClient) FetchLatestSchedule(
	ctx context.Context,
	event *Event,
) (*Schedule, error) {
	url := event.LatestScheduleURL()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create schedule request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil, fmt.Errorf("GET %s: unexpected status %s", url, resp.Status)
	}

	var schedule Schedule

	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&schedule); err != nil {
		return nil, fmt.Errorf("decode schedule: %w", err)
	}

	return &schedule, nil
}
