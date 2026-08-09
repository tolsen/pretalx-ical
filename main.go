// Copyright 2026 Timothy Olsen
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	eventFlag := flag.String("event", "", "pretalx event URL")
	outputFlag := flag.String("output", ".", "directory for generated calendars")
	flag.Parse()

	if *eventFlag == "" {
		fmt.Fprintln(os.Stderr, "pretalx-ical: -event is required")
		os.Exit(2)
	}

	event, err := ParseEvent(*eventFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pretalx-ical: %v\n", err)
		os.Exit(1)
	}

	lastModified, err := oldestCalendarMTime(*outputFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pretalx-ical: inspect output directory: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := NewPretalxClient(nil)

	changed, upstreamModified, err := client.ScheduleChanged(
		ctx,
		event.FeedURL(),
		lastModified,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pretalx-ical: check schedule: %v\n", err)
		os.Exit(1)
	}

	if !changed {
		return
	}

	schedule, err := client.FetchLatestSchedule(ctx, event)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pretalx-ical: fetch schedule: %v\n", err)
		os.Exit(1)
	}

	counts := make(map[string]int)
	for _, submission := range schedule.Slots {
		counts[submission.SubmissionType.EN]++
	}

	fmt.Printf("schedule modified %s\n", upstreamModified.Format(time.RFC3339))
	for submissionType, count := range counts {
		fmt.Printf("%s: %d\n", submissionType, count)
	}

	// Next:
	// generateCalendars(*outputFlag, event, schedule, upstreamModified)
}
