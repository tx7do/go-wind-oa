package oss

import (
	"bytes"
	"context"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/tx7do/go-utils/trans"
)

func TestUploadContext(t *testing.T) {
	r, sz := UploadReaderFromContext(context.Background())
	assert.Nil(t, r)
	assert.Equal(t, int64(0), sz)

	buf := bytes.NewReader([]byte("hello"))
	ctx := WithUploadReader(context.Background(), buf, 5)
	gotR, gotSz := UploadReaderFromContext(ctx)
	assert.Equal(t, buf, gotR)
	assert.Equal(t, int64(5), gotSz)
}

func TestDetectFileType(t *testing.T) {
	cases := []struct {
		name     string
		data     []byte
		wantMime string
		wantExt  string
	}{
		{"png", []byte("\x89PNG\r\n\x1a\n1234"), "image/png", ".png"},
		{"jpeg", []byte{0xff, 0xd8, 0xff, 0xe0}, "image/jpeg", ".jpg"},
		{"gif", []byte("GIF89a1234"), "image/gif", ".gif"},
		{"pdf", []byte("%PDF-1.4"), "application/pdf", ".pdf"},
		{"zip", []byte("PK\x03\x04test"), "application/zip", ".zip"},
		{"mp4", []byte{0, 0, 0, 0, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'}, "video/mp4", ".mp4"},
		{"mp3 id3", []byte("ID3\x03\x00"), "audio/mpeg", ".mp3"},
		{"mp3 frame", []byte{0xff, 0xfb, 0x90}, "audio/mpeg", ".mp3"},
		{"wav", append([]byte("RIFF\x00\x00\x00\x00WAVE"), 0, 0), "audio/wav", ".wav"},
		{"bmp", []byte("BM\x00\x00"), "image/bmp", ".bmp"},
		{"plain text", []byte("hello world"), "text/plain; charset=utf-8", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mime, ext := DetectFileType(tc.data)
			assert.Equal(t, tc.wantMime, mime)
			if tc.wantExt != "" {
				assert.Equal(t, tc.wantExt, ext)
			}
		})
	}
}

func TestOssHelpers_ObjectAndRange(t *testing.T) {
	assert.Contains(t, GenerateFileName(".txt", GenerateFileNameTypeTimeBase), ".txt")
	assert.Contains(t, GenerateFileName(".txt", GenerateFileNameTypeUUID), ".txt")

	assert.Equal(t, "a/b/"+GenerateObjectName("", "txt", GenerateFileNameTypeUUID)[:0], "a/b/")
	assert.Contains(t, GenerateObjectName("/dir/sub/", "txt", GenerateFileNameTypeUUID), "dir/sub/")
	assert.NotContains(t, GenerateObjectName("", "txt", GenerateFileNameTypeUUID), "/")

	assert.Contains(t, EnsureObjectName("docs", "report.pdf", "", ""), "docs/")
	assert.Contains(t, EnsureObjectName("docs", "noext", "image/png", GenerateFileNameTypeUUID), ".png")

	objName, fileName := JoinObjectName("image/png", trans.Ptr("2026"), nil)
	assert.Equal(t, "2026/"+fileName, objName)
	assert.Equal(t, "a.png", func() string { o, _ := JoinObjectName("image/png", nil, trans.Ptr("a.png")); return o }())

	assert.Equal(t, "http://host/bucket/a/b", JoinObjectUrl("http://host/", "/bucket/", "/a/b"))
	assert.Equal(t, "", ReplaceEndpointHost("", "new", "old"))
	assert.Equal(t, "http://old/x", ReplaceEndpointHost("http://old/x", "", "old"))
	assert.Equal(t, "http://new/x", ReplaceEndpointHost("http://old/x", "new", "old"))

	assert.Equal(t, "", ExtractFileExtension(".hidden"))
	assert.Equal(t, "", ExtractFileExtension("noext"))
	assert.Equal(t, "pdf", ExtractFileExtension("report.PDF"))

	assert.Equal(t, "pdf", EnsureFileExtension("a.pdf", ""))
	assert.Equal(t, ".png", EnsureFileExtension("noext", "image/png"))
	assert.Equal(t, "bin", EnsureFileExtension("noext", ""))

	// SetDownloadRange
	SetDownloadRange(nil, trans.Int64(0), trans.Int64(10))
	var opts minio.GetObjectOptions
	SetDownloadRange(&opts, trans.Int64(0), trans.Int64(10))
	SetDownloadRange(&opts, trans.Int64(5), nil)
	SetDownloadRange(&opts, nil, trans.Int64(10))
}
