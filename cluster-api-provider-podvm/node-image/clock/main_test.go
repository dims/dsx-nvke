// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGuardWait(t *testing.T) {
	const interval = 250 * time.Millisecond
	tests := map[string]struct {
		rtc       bool
		syncAfter int   // the read of the clock status that says synchronized, from 1. 0 is never
		statusErr error // the error of each read of the clock status
		limit     time.Duration

		wantElapsed time.Duration
		wantWaited  bool
		wantReads   int
		wantErr     string
	}{
		"a machine with an RTC does not wait and does not read the clock status": {
			rtc: true, limit: time.Minute,
		},
		"no RTC and a synchronized clock at the first read": {
			syncAfter: 1, limit: time.Minute,
			wantWaited: true, wantReads: 1,
		},
		"no RTC and a clock that is synchronized at the fifth read": {
			syncAfter: 5, limit: time.Minute,
			wantElapsed: 4 * interval, wantWaited: true, wantReads: 5,
		},
		"no RTC and a clock that is synchronized at the limit": {
			syncAfter: 5, limit: 4 * interval,
			wantElapsed: 4 * interval, wantWaited: true, wantReads: 5,
		},
		"no RTC and a clock that is never synchronized stops at the limit": {
			limit:       time.Second,
			wantElapsed: time.Second, wantWaited: true, wantReads: 5,
			wantErr: "the clock is not synchronized after 1s",
		},
		"a clock status that cannot be read stops at once": {
			statusErr:  errors.New("adjtimex: operation not permitted"),
			limit:      time.Minute,
			wantWaited: true, wantReads: 1,
			wantErr: "reading the clock status: adjtimex: operation not permitted",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			// The clock of the test moves only in sleep.
			clock := time.Date(2026, time.April, 15, 18, 32, 54, 0, time.UTC)
			reads := 0
			g := guard{
				hasRTC: func() bool { return test.rtc },
				unsynced: func() (bool, error) {
					reads++
					return reads != test.syncAfter, test.statusErr
				},
				now:      func() time.Time { return clock },
				sleep:    func(d time.Duration) { clock = clock.Add(d) },
				limit:    test.limit,
				interval: interval,
			}

			elapsed, waited, err := g.wait()

			if test.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.EqualError(t, err, test.wantErr)
			}
			assert.Equal(t, test.wantElapsed, elapsed)
			assert.Equal(t, test.wantWaited, waited)
			assert.Equal(t, test.wantReads, reads)
		})
	}
}
