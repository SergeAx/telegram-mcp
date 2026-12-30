package tg

import (
	"errors"
	"slices"
	"strings"

	"github.com/gotd/td/tg"
)

type MediaInfo struct {
	Type     string `json:"type"`
	FileName string `json:"file_name,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
	Size     int64  `json:"size,omitzero"`
}

// describeMedia skips link previews: the link is already in the text.
func describeMedia(media tg.MessageMediaClass) *MediaInfo {
	switch m := media.(type) {
	case nil, *tg.MessageMediaEmpty, *tg.MessageMediaWebPage:
		return nil
	case *tg.MessageMediaDocument:
		mediaType := documentType(m)
		doc, ok := messageDocument(m)
		if !ok {
			return &MediaInfo{Type: mediaType}
		}

		return &MediaInfo{
			Type:     mediaType,
			FileName: documentFileName(doc),
			MimeType: doc.MimeType,
			Size:     doc.Size,
		}
	default:
		return &MediaInfo{Type: strings.ToLower(strings.TrimPrefix(media.TypeName(), "messageMedia"))}
	}
}

func documentType(m *tg.MessageMediaDocument) string {
	switch {
	case m.Voice:
		return "voice"
	case m.Round:
		return "round_video"
	default:
		return "document"
	}
}

func hasSpeech(media tg.MessageMediaClass) bool {
	m, ok := media.(*tg.MessageMediaDocument)

	return ok && (m.Voice || m.Round)
}

type attachment struct {
	location tg.InputFileLocationClass
	name     string
	mimeType string
	size     int64
}

func messageAttachment(media tg.MessageMediaClass) (attachment, error) {
	switch m := media.(type) {
	case *tg.MessageMediaDocument:
		doc, ok := messageDocument(m)
		if !ok {
			return attachment{}, errors.New("the document is no longer available")
		}

		return attachment{
			location: doc.AsInputDocumentFileLocation(""),
			name:     documentFileName(doc),
			mimeType: doc.MimeType,
			size:     doc.Size,
		}, nil
	case *tg.MessageMediaPhoto:
		photo, ok := m.Photo.(*tg.Photo)
		if !ok {
			return attachment{}, errors.New("the photo is no longer available")
		}
		sizeType, size := largestPhotoSize(photo.Sizes)
		if sizeType == "" {
			return attachment{}, errors.New("the photo has no downloadable size")
		}

		return attachment{
			location: photo.AsInputPhotoFileLocation(sizeType),
			name:     "photo.jpg",
			mimeType: "image/jpeg",
			size:     int64(size),
		}, nil
	default:
		return attachment{}, errors.New("no document or photo attached")
	}
}

// largestPhotoSize skips the previews that come inline, not as files.
func largestPhotoSize(sizes []tg.PhotoSizeClass) (sizeType string, size int) {
	var largest int
	for _, s := range sizes {
		switch v := s.(type) {
		case *tg.PhotoSize:
			if area := v.W * v.H; area > largest {
				largest, sizeType, size = area, v.Type, v.Size
			}
		case *tg.PhotoSizeProgressive:
			if area := v.W * v.H; area > largest && len(v.Sizes) > 0 {
				largest, sizeType, size = area, v.Type, slices.Max(v.Sizes)
			}
		}
	}

	return sizeType, size
}

func messageDocument(m *tg.MessageMediaDocument) (*tg.Document, bool) {
	d, ok := m.GetDocument()
	if !ok {
		return nil, false
	}

	doc, ok := d.(*tg.Document)

	return doc, ok
}

func documentFileName(doc *tg.Document) string {
	for _, attr := range doc.Attributes {
		if f, ok := attr.(*tg.DocumentAttributeFilename); ok {
			return f.FileName
		}
	}

	return ""
}
