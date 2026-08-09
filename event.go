// Copyright 2026 Timothy Olsen
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"net/url"
	"path"
	"strings"
)

type Event struct {
	URL  *url.URL
	Slug string
}

func ParseEvent(rawURL string) (*Event, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("parse event URL: %w", err)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("event URL must use http or https")
	}

	if u.Host == "" {
		return nil, fmt.Errorf("event URL has no host")
	}

	cleanPath := strings.Trim(u.Path, "/")
	if cleanPath == "" {
		return nil, fmt.Errorf("event URL has no event slug")
	}

	slug := path.Base(cleanPath)

	u.Path = "/" + cleanPath + "/"
	u.RawPath = ""
	u.RawQuery = ""
	u.Fragment = ""

	return &Event{
		URL:  u,
		Slug: slug,
	}, nil
}

func (e *Event) FeedURL() string {
	u := *e.URL
	u.Path = path.Join(u.Path, "schedule/feed.xml")
	return u.String()
}

func (e *Event) LatestScheduleURL() string {
	u := *e.URL
	u.Path = path.Join(
		"/api/events",
		e.Slug,
		"schedules/latest/",
	)

	q := u.Query()

	for _, expand := range []string{
		"slots",
		"slots.room",
		"slots.submission",
		"slots.submission.speakers",
		"slots.submission.submission_type",
		"slots.submission.track",
	} {
		q.Add("expand", expand)
	}

	u.RawQuery = q.Encode()
	return u.String()
}

func (e *Event) SubmissionURL(code string) string {
	u := *e.URL
	u.Path = path.Join(u.Path, "talk", code) + "/"
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}

func (e *Event) UID(code string) string {
	return code + "." + e.Slug + "@" + e.URL.Hostname()
}
