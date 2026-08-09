// Copyright 2026 Timothy Olsen
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

type calendarGroup struct {
	Name        string
	Filename    string
	Submissions []Submission
}

func oldestCalendarMTime(dir string) (*time.Time, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	var oldest *time.Time

	for _, entry := range entries {
		if entry.IsDir() ||
			!strings.EqualFold(filepath.Ext(entry.Name()), ".ics") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", entry.Name(), err)
		}

		mtime := info.ModTime()

		if oldest == nil || mtime.Before(*oldest) {
			t := mtime
			oldest = &t
		}
	}

	return oldest, nil
}

func publishCalendars(
	dir string,
	event *Event,
	schedule *Schedule,
	modified time.Time,
) error {
	groups, err := groupCalendars(schedule)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create output directory %s: %w", dir, err)
	}

	type stagedFile struct {
		tmp   string
		final string
	}

	staged := make([]stagedFile, 0, len(groups))
	success := false

	defer func() {
		if success {
			return
		}

		for _, file := range staged {
			_ = os.Remove(file.tmp)
		}
	}()

	expected := make(map[string]bool, len(groups))

	for _, group := range groups {
		data, err := renderCalendar(
			event,
			event.Slug+" — "+group.Name,
			group.Submissions,
			modified,
		)
		if err != nil {
			return err
		}

		tmp, err := os.CreateTemp(dir, "."+group.Filename+".*")
		if err != nil {
			return fmt.Errorf("create temporary calendar: %w", err)
		}

		tmpName := tmp.Name()

		if _, err := tmp.Write(data); err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
			return fmt.Errorf("write %s: %w", tmpName, err)
		}

		if err := tmp.Chmod(0644); err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
			return fmt.Errorf("chmod %s: %w", tmpName, err)
		}

		if err := tmp.Close(); err != nil {
			_ = os.Remove(tmpName)
			return fmt.Errorf("close %s: %w", tmpName, err)
		}

		if err := os.Chtimes(tmpName, modified, modified); err != nil {
			_ = os.Remove(tmpName)
			return fmt.Errorf("set times on %s: %w", tmpName, err)
		}

		final := filepath.Join(dir, group.Filename)

		staged = append(staged, stagedFile{
			tmp:   tmpName,
			final: final,
		})

		expected[group.Filename] = true
	}

	/*
		All rendering and staging succeeded before anything public changes.
	*/

	for _, file := range staged {
		if err := os.Rename(file.tmp, file.final); err != nil {
			return fmt.Errorf(
				"rename %s to %s: %w",
				file.tmp,
				file.final,
				err,
			)
		}
	}

	/*
		Remove feeds for submission types that no longer exist.
		This output directory is assumed to be owned by pretalx-ical.
	*/

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read output directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() ||
			!strings.EqualFold(filepath.Ext(entry.Name()), ".ics") ||
			expected[entry.Name()] {
			continue
		}

		path := filepath.Join(dir, entry.Name())

		if err := os.Remove(path); err != nil {
			return fmt.Errorf("remove stale calendar %s: %w", path, err)
		}
	}

	success = true
	return nil
}

func groupCalendars(schedule *Schedule) ([]calendarGroup, error) {
	type groupKey struct {
		id   int
		name string
	}

	byType := make(map[groupKey][]Submission)

	for _, submission := range schedule.Slots {
		name := submission.SubmissionType.Text(submission.ContentLocale)
		if name == "" {
			return nil, fmt.Errorf(
				"submission %s has no submission type name",
				submission.Code,
			)
		}

		key := groupKey{
			id:   submission.SubmissionTypeID,
			name: name,
		}

		byType[key] = append(byType[key], submission)
	}

	groups := make([]calendarGroup, 0, len(byType))
	filenames := make(map[string]string)

	for key, submissions := range byType {
		filename := calendarFilename(key.name)

		if previous, exists := filenames[filename]; exists {
			return nil, fmt.Errorf(
				"submission types %q and %q map to the same filename %q",
				previous,
				key.name,
				filename,
			)
		}

		filenames[filename] = key.name

		sort.Slice(submissions, func(i, j int) bool {
			if submissions[i].Slot.Start != submissions[j].Slot.Start {
				return submissions[i].Slot.Start < submissions[j].Slot.Start
			}
			return submissions[i].Code < submissions[j].Code
		})

		groups = append(groups, calendarGroup{
			Name:        key.name,
			Filename:    filename,
			Submissions: submissions,
		})
	}

	sort.Slice(groups, func(i, j int) bool {
		return groups[i].Filename < groups[j].Filename
	})

	return groups, nil
}

func calendarFilename(name string) string {
	var b strings.Builder
	dash := false

	for _, r := range strings.ToLower(name) {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
			b.WriteRune(r)
			dash = false

		default:
			if b.Len() != 0 && !dash {
				b.WriteByte('-')
				dash = true
			}
		}
	}

	base := strings.Trim(b.String(), "-")
	if base == "" {
		base = "calendar"
	}

	return base + ".ics"
}
