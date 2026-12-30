package tg

import (
	"testing"

	"github.com/gotd/td/tg"
)

func TestDescribeMediaDocumentType(t *testing.T) {
	for want, tc := range map[string]struct {
		media  *tg.MessageMediaDocument
		speech bool
	}{
		"document":    {&tg.MessageMediaDocument{}, false},
		"voice":       {&tg.MessageMediaDocument{Voice: true}, true},
		"round_video": {&tg.MessageMediaDocument{Video: true, Round: true}, true},
	} {
		t.Run(want, func(t *testing.T) {
			tc.media.SetDocument(&tg.Document{MimeType: "audio/ogg", Size: 5})
			if got := describeMedia(tc.media); got.Type != want || got.Size != 5 {
				t.Errorf("describeMedia() = %+v, want type %s and size 5", got, want)
			}
			if got := hasSpeech(tc.media); got != tc.speech {
				t.Errorf("hasSpeech() = %t, want %t", got, tc.speech)
			}
		})
	}
}

func TestMessageAttachmentPhoto(t *testing.T) {
	got, err := messageAttachment(&tg.MessageMediaPhoto{Photo: &tg.Photo{
		ID: 7,
		Sizes: []tg.PhotoSizeClass{
			&tg.PhotoStrippedSize{Type: "i"},
			&tg.PhotoSize{Type: "m", W: 320, H: 180, Size: 9_000},
			&tg.PhotoSizeProgressive{Type: "y", W: 1280, H: 720, Sizes: []int{10_000, 90_000, 50_000}},
			&tg.PhotoSize{Type: "x", W: 800, H: 450, Size: 40_000},
		},
	}})
	if err != nil {
		t.Fatal(err)
	}

	loc, ok := got.location.(*tg.InputPhotoFileLocation)
	if !ok || loc.ID != 7 || loc.ThumbSize != "y" {
		t.Errorf("location = %v, want size y of photo 7", got.location)
	}
	if got.size != 90_000 || got.name != "photo.jpg" || got.mimeType != "image/jpeg" {
		t.Errorf("attachment = %+v, want a 90000-byte photo.jpg", got)
	}
}

func TestMessageAttachmentDocument(t *testing.T) {
	media := &tg.MessageMediaDocument{}
	media.SetDocument(&tg.Document{
		ID:         9,
		MimeType:   "application/pdf",
		Size:       1234,
		Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeFilename{FileName: "report.pdf"}},
	})

	got, err := messageAttachment(media)
	if err != nil {
		t.Fatal(err)
	}
	if loc, ok := got.location.(*tg.InputDocumentFileLocation); !ok || loc.ID != 9 {
		t.Errorf("location = %v, want document 9", got.location)
	}
	if got.size != 1234 || got.name != "report.pdf" || got.mimeType != "application/pdf" {
		t.Errorf("attachment = %+v, want a 1234-byte report.pdf", got)
	}
}

func TestMessageAttachmentMissing(t *testing.T) {
	for name, media := range map[string]tg.MessageMediaClass{
		"text only":          nil,
		"link preview":       &tg.MessageMediaWebPage{},
		"expired photo":      &tg.MessageMediaPhoto{},
		"deleted photo":      &tg.MessageMediaPhoto{Photo: &tg.PhotoEmpty{ID: 7}},
		"inline preview":     &tg.MessageMediaPhoto{Photo: &tg.Photo{Sizes: []tg.PhotoSizeClass{&tg.PhotoStrippedSize{Type: "i"}}}},
		"expired document":   &tg.MessageMediaDocument{},
		"unsupported (poll)": &tg.MessageMediaPoll{},
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := messageAttachment(media); err == nil {
				t.Errorf("messageAttachment() = %+v, want an error", got)
			}
		})
	}
}
