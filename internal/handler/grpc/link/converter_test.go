package link

import (
	"testing"
	"time"
	"url-shortener/internal/model"
)

func TestToProtoLinkSuccess(t *testing.T) {
	existing := model.Link{ID: 42, LongURL: "https://example.com", ShortCode: "aB3dE12", CreatedAt: time.Date(2025, 1, 2, 12, 30, 45, 123456789, time.UTC)}

	result := toProtoLink(&existing)

	if result == nil {
		t.Fatal("result should not be nil")
	}

	if result.Id != existing.ID {
		t.Fatal("result id should be equal")
	}
	if result.LongUrl != existing.LongURL {
		t.Fatal("result long url should be equal")
	}
	if result.ShortCode != existing.ShortCode {
		t.Fatal("result short code should be equal")
	}
	if result.CreatedAt == nil {
		t.Fatal("result created time should be equal")
	}
	if !existing.CreatedAt.Equal(result.CreatedAt.AsTime()) {
		t.Fatal("result created time should be equal")
	}
}

func TestToProtoLinkNil(t *testing.T) {
	result := toProtoLink(nil)

	if result != nil {
		t.Fatal("result should be nil")
	}
}

func TestToProtoLinkZeroValues(t *testing.T) {
	second := &model.Link{}

	result := toProtoLink(second)

	if result == nil {
		t.Fatal("result should not be nil")
	}

	if result.Id != 0 {
		t.Fatal("result id should be equal")
	}
	if result.LongUrl != "" {
		t.Fatal("result long url should be equal")
	}
	if result.ShortCode != "" {
		t.Fatal("result short code should be equal")
	}
	if !result.CreatedAt.AsTime().IsZero() {
		t.Fatal("result created time should be equal")
	}
}
