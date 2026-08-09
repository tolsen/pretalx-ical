// Copyright 2026 Timothy Olsen
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

func renderCalendar(
	event *Event,
	name string,
	submissions []Submission,
	modified time.Time,
) ([]byte, error) {
	var buf bytes.Buffer

	writeICalLine(&buf, "BEGIN:VCALENDAR")
	writeICalLine(&buf, "VERSION:2.0")
	writeICalLine(&buf, "PRODID:-//pretalx-ical//EN")
	writeICalLine(&buf, "CALSCALE:GREGORIAN")
	writeICalLine(&buf, "METHOD:PUBLISH")
	writeICalLine(&buf, "X-WR-CALNAME:"+escapeICalText(name))

	for _, submission := range submissions {
		if err := renderEvent(&buf, event, submission, modified); err != nil {
			return nil, fmt.Errorf(
				"render submission %q (%s): %w",
				submission.Title,
				submission.Code,
				err,
			)
		}
	}

	writeICalLine(&buf, "END:VCALENDAR")

	return buf.Bytes(), nil
}

func renderEvent(
	buf *bytes.Buffer,
	event *Event,
	submission Submission,
	modified time.Time,
) error {
	start, err := time.Parse(time.RFC3339, submission.Slot.Start)
	if err != nil {
		return fmt.Errorf("parse start time %q: %w", submission.Slot.Start, err)
	}

	end, err := time.Parse(time.RFC3339, submission.Slot.End)
	if err != nil {
		return fmt.Errorf("parse end time %q: %w", submission.Slot.End, err)
	}

	writeICalLine(buf, "BEGIN:VEVENT")
	writeICalLine(buf, "UID:"+escapeICalText(event.UID(submission.Code)))
	writeICalLine(buf, "DTSTAMP:"+icalTime(modified))
	writeICalLine(buf, "LAST-MODIFIED:"+icalTime(modified))
	writeICalLine(buf, "DTSTART:"+icalTime(start))
	writeICalLine(buf, "DTEND:"+icalTime(end))
	writeICalLine(buf, "SUMMARY:"+escapeICalText(submission.Title))

	room := submission.Slot.Room.Text(submission.ContentLocale)
	if room != "" {
		writeICalLine(buf, "LOCATION:"+escapeICalText(room))
	}

	description := eventDescription(submission)
	if description != "" {
		writeICalLine(buf, "DESCRIPTION:"+escapeICalText(description))
	}

	writeICalLine(buf, "URL:"+event.SubmissionURL(submission.Code))
	writeICalLine(buf, "END:VEVENT")

	return nil
}

func eventDescription(submission Submission) string {
	var sections []string

	if len(submission.Speakers) != 0 {
		names := make([]string, 0, len(submission.Speakers))
		for _, speaker := range submission.Speakers {
			if speaker.Name != "" {
				names = append(names, speaker.Name)
			}
		}

		if len(names) != 0 {
			sections = append(sections, "Speakers: "+strings.Join(names, ", "))
		}
	}

	if submission.Abstract != "" {
		sections = append(sections, submission.Abstract)
	}

	if submission.Description != "" &&
		submission.Description != submission.Abstract {
		sections = append(sections, submission.Description)
	}

	return strings.Join(sections, "\n\n")
}

func icalTime(t time.Time) string {
	return t.UTC().Format("20060102T150405Z")
}

func escapeICalText(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, ";", `\;`)
	s = strings.ReplaceAll(s, ",", `\,`)
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, "\n", `\n`)
	return s
}

func writeICalLine(buf *bytes.Buffer, line string) {
	const firstLimit = 75
	const continuationLimit = 74

	first := true

	for len(line) > 0 {
		limit := continuationLimit
		if first {
			limit = firstLimit
		}

		n := prefixBytes(line, limit)

		if !first {
			buf.WriteByte(' ')
		}

		buf.WriteString(line[:n])
		buf.WriteString("\r\n")

		line = line[n:]
		first = false
	}

	if first {
		buf.WriteString("\r\n")
	}
}

func prefixBytes(s string, limit int) int {
	if len(s) <= limit {
		return len(s)
	}

	n := 0

	for n < len(s) {
		_, size := utf8.DecodeRuneInString(s[n:])
		if n+size > limit {
			break
		}
		n += size
	}

	return n
}
