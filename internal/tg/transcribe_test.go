package tg

import (
	"context"
	"encoding/json"
	"testing"
	"testing/synctest"

	"github.com/gotd/td/tg"
)

func TestFollowTranscription(t *testing.T) {
	const partial, full = "hello", "hello world"

	for name, tc := range map[string]struct {
		result      tg.MessagesTranscribedAudio
		updates     []*tg.UpdateTranscribedAudio
		wantText    string
		wantPending bool
	}{
		"already complete": {
			result:   tg.MessagesTranscribedAudio{TranscriptionID: 1, Text: full},
			wantText: full,
		},
		"completed by updates": {
			result: tg.MessagesTranscribedAudio{TranscriptionID: 1, Pending: true},
			updates: []*tg.UpdateTranscribedAudio{
				{TranscriptionID: 1, Text: partial, Pending: true},
				{TranscriptionID: 1, Text: full},
			},
			wantText: full,
		},
		"someone else's update": {
			result: tg.MessagesTranscribedAudio{TranscriptionID: 1, Text: partial, Pending: true},
			updates: []*tg.UpdateTranscribedAudio{
				{TranscriptionID: 2, Text: "goodbye"},
			},
			wantText:    partial,
			wantPending: true,
		},
		"out of time": {
			result: tg.MessagesTranscribedAudio{TranscriptionID: 1, Pending: true},
			updates: []*tg.UpdateTranscribedAudio{
				{TranscriptionID: 1, Text: partial, Pending: true},
			},
			wantText:    partial,
			wantPending: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), transcriptionWait)
				defer cancel()

				updates := make(chan *tg.UpdateTranscribedAudio)
				go func() {
					for _, u := range tc.updates {
						updates <- u
					}
				}()

				followTranscription(ctx, &tc.result, updates)

				if tc.result.Text != tc.wantText || tc.result.Pending != tc.wantPending {
					t.Errorf("got %q, pending %t; want %q, pending %t",
						tc.result.Text, tc.result.Pending, tc.wantText, tc.wantPending)
				}
			})
		})
	}
}

func TestTranscribeResponseTrial(t *testing.T) {
	premium := &tg.MessagesTranscribedAudio{Text: "hi"}

	lastTrial := &tg.MessagesTranscribedAudio{Text: "hi"}
	lastTrial.SetTrialRemainsNum(0)

	for name, tc := range map[string]struct {
		result *tg.MessagesTranscribedAudio
		want   string
	}{
		"premium":    {premium, `{"text":"hi"}`},
		"last trial": {lastTrial, `{"text":"hi","trial":{"remaining":0}}`},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := json.Marshal(transcribeResponse(tc.result))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}
