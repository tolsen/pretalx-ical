// Copyright 2026 Timothy Olsen
// SPDX-License-Identifier: Apache-2.0

package main

type Schedule struct {
	Slots []Submission `json:"slots"`
}

type Submission struct {
	Code           string         `json:"code"`
	Speakers       []Speaker      `json:"speakers"`
	Title          string         `json:"title"`
	SubmissionType LocalizedValue `json:"submission_type"`
	Abstract       string         `json:"abstract"`
	Description    string         `json:"description"`
	ContentLocale  string         `json:"content_locale"`
	Slot           Slot           `json:"slot"`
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

type LocalizedValue struct {
	EN string `json:"en"`
}
