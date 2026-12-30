package tg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
)

const (
	testDraftDate = 1731700000
	newText       = "new"
)

type fakeDrafts struct {
	dialogs []tg.DialogClass
	topics  []tg.ForumTopicClass
	err     error
	saved   *tg.MessagesSaveDraftRequest
}

func draftsWith(draft tg.DraftMessageClass) *fakeDrafts {
	return &fakeDrafts{
		dialogs: []tg.DialogClass{&tg.Dialog{Draft: draft}},
		topics:  []tg.ForumTopicClass{&tg.ForumTopic{ID: 42, Draft: draft}},
	}
}

func (f *fakeDrafts) Invoke(_ context.Context, input bin.Encoder, output bin.Decoder) error {
	switch req := input.(type) {
	case *tg.MessagesGetPeerDialogsRequest:
		output.(*tg.MessagesPeerDialogs).Dialogs = f.dialogs

		return f.err
	case *tg.MessagesGetForumTopicsByIDRequest:
		output.(*tg.MessagesForumTopics).Topics = f.topics

		return f.err
	case *tg.MessagesSaveDraftRequest:
		f.saved = req
		output.(*tg.BoolBox).Bool = &tg.BoolTrue{}

		return nil
	default:
		return fmt.Errorf("unexpected call: %T", input)
	}
}

func TestSaveDraft(t *testing.T) {
	text := func(s string) *tg.DraftMessage { return &tg.DraftMessage{Message: s, Date: testDraftDate} }
	reply := func(msg, topic int) *tg.DraftMessage {
		return &tg.DraftMessage{ReplyTo: &tg.InputReplyToMessage{ReplyToMsgID: msg, TopMsgID: topic}, Date: testDraftDate}
	}
	media := &tg.DraftMessage{Media: &tg.InputMediaPhoto{}, Date: testDraftDate}
	rich := &tg.DraftMessage{Date: testDraftDate}
	rich.SetRichMessage(tg.RichMessage{Blocks: []tg.PageBlockClass{&tg.PageBlockParagraph{Text: &tg.TextPlain{Text: "rich"}}}})

	kept := func(s string) *DraftInfo {
		return &DraftInfo{Text: s, When: time.Unix(testDraftDate, 0).Format(time.DateTime)}
	}

	for _, tc := range []struct {
		name  string
		draft tg.DraftMessageClass
		args  DraftArguments
		kept  *DraftInfo
	}{
		{"no draft", nil, DraftArguments{Text: newText}, nil},
		{"empty draft", &tg.DraftMessageEmpty{Date: testDraftDate}, DraftArguments{Text: newText}, nil},
		{"same text", text(newText), DraftArguments{Text: newText}, nil},
		{"different text", text("old"), DraftArguments{Text: newText}, kept("old")},
		{"rich text", rich, DraftArguments{Text: newText}, kept("rich")},
		{"media only", media, DraftArguments{Text: newText}, kept("")},
		{"reply only", reply(57, 0), DraftArguments{Text: newText}, kept("")},
		{"different text replaced", text("old"), DraftArguments{Text: newText, Replace: true}, nil},
		{"media replaced", media, DraftArguments{Text: newText, Replace: true}, nil},
		{"clear nothing", nil, DraftArguments{}, nil},
		{"clear text", text("old"), DraftArguments{}, kept("old")},
		{"clear a reply", reply(57, 0), DraftArguments{}, kept("")},
		{"clear with replace", text("old"), DraftArguments{Replace: true}, nil},
		{"no draft in a topic", nil, DraftArguments{Topic: 42, Text: newText}, nil},
		{"different text in a topic", text("old"), DraftArguments{Topic: 42, Text: newText}, kept("old")},
		{"reply in a topic", reply(57, 42), DraftArguments{Topic: 42, Text: newText}, kept("")},
		{"cleared draft that names its topic", reply(0, 42), DraftArguments{Topic: 42, Text: newText}, nil},
		{"cleared draft that replies to its topic", reply(42, 0), DraftArguments{Topic: 42, Text: newText}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := draftsWith(tc.draft)
			got, err := saveDraft(t.Context(), tg.NewClient(fake), &tg.InputPeerSelf{}, tc.args)
			if err != nil {
				t.Fatal(err)
			}

			if tc.kept == nil {
				if !got.Success || got.Draft != nil || fake.saved == nil || fake.saved.Message != tc.args.Text {
					t.Errorf("got %+v, saved %v; want the text saved", got, fake.saved)
				}

				return
			}
			if got.Success || got.Reason == "" || fake.saved != nil {
				t.Errorf("got %+v, saved %v; want a refusal and nothing saved", got, fake.saved)
			}
			if got.Draft == nil || *got.Draft != *tc.kept {
				t.Errorf("draft = %+v, want %+v", got.Draft, tc.kept)
			}
		})
	}
}

func TestSaveDraftUnreadable(t *testing.T) {
	failing := draftsWith(nil)
	failing.err = errors.New("no luck")

	for _, tc := range []struct {
		name string
		fake *fakeDrafts
		args DraftArguments
	}{
		{"failed call", failing, DraftArguments{Text: newText}},
		{"failed call with replace", failing, DraftArguments{Text: newText, Replace: true}},
		{"failed call for a topic", failing, DraftArguments{Topic: 42, Text: newText}},
		{"dialog missing from the answer", &fakeDrafts{}, DraftArguments{Text: newText}},
		{"topic missing from the answer", &fakeDrafts{}, DraftArguments{Topic: 42, Text: newText}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := saveDraft(t.Context(), tg.NewClient(tc.fake), &tg.InputPeerSelf{}, tc.args); err == nil {
				t.Errorf("got %+v, want an error", got)
			}
			if tc.fake.saved != nil {
				t.Errorf("saved %v, want nothing saved", tc.fake.saved)
			}
		})
	}
}

func TestHistoryDraft(t *testing.T) {
	fake := &fakeDrafts{
		dialogs: []tg.DialogClass{&tg.Dialog{Draft: &tg.DraftMessage{Message: "in the dialog", Date: testDraftDate}}},
		topics: []tg.ForumTopicClass{
			&tg.ForumTopic{ID: 42, Draft: &tg.DraftMessage{Message: "in the topic", Date: testDraftDate}},
		},
	}
	failing := draftsWith(nil)
	failing.err = errors.New("no luck")
	when := time.Unix(testDraftDate, 0).Format(time.DateTime)

	for _, tc := range []struct {
		name string
		fake *fakeDrafts
		args HistoryArguments
		want string
	}{
		{"dialog", fake, HistoryArguments{}, `{"messages":null,"draft":{"text":"in the dialog","when":"` + when + `"}}`},
		{"topic", fake, HistoryArguments{Topic: 42}, `{"messages":null,"draft":{"text":"in the topic","when":"` + when + `"}}`},
		{"no draft", draftsWith(nil), HistoryArguments{}, `{"messages":null}`},
		{"later page", failing, HistoryArguments{Offset: 100}, `{"messages":null}`},
		{
			"unreadable", failing, HistoryArguments{},
			`{"messages":null,"draft_unknown":"the draft could not be read: get dialog: no luck"}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var rsp HistoryResponse
			rsp.addDraft(t.Context(), tg.NewClient(tc.fake), &tg.InputPeerSelf{}, tc.args)
			got, err := json.Marshal(rsp)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}
