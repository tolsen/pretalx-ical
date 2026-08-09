// Copyright 2026 Timothy Olsen
// SPDX-License-Identifier: Apache-2.0

package main

import "sort"

type Schedule struct {
	Slots []Submission `json:"slots"`
}

type Submission struct {
	Code             string         `json:"code"`
	Speakers         []Speaker      `json:"speakers"`
	Title            string         `json:"title"`
	SubmissionType   LocalizedValue `json:"submission_type"`
	SubmissionTypeID int            `json:"submission_type_id"`
	Abstract         string         `json:"abstract"`
	Description      string         `json:"description"`
	ContentLocale    string         `json:"content_locale"`
	Slot             Slot           `json:"slot"`
}

type Speaker struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Slot struct {
	Room  LocalizedValue `json:"room"`
	Start string         `json:"start"`
	End   string         `json:"end"`
}

type LocalizedValue map[string]string

func (v LocalizedValue) Text(preferred string) string {
	if preferred != "" {
		if text := v[preferred]; text != "" {
			return text
		}
	}

	if text := v["en"]; text != "" {
		return text
	}

	keys := make([]string, 0, len(v))
	for key := range v {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		if v[key] != "" {
			return v[key]
		}
	}

	return ""
}
