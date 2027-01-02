package server

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	nethttp "net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-authz/engine/noop"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	auditV1 "go-wind-oa/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-oa/api/gen/go/authentication/service/v1"
	storageV1 "go-wind-oa/api/gen/go/storage/service/v1"
	"go-wind-oa/app/admin/service/internal/service"
	"go-wind-oa/pkg/middleware/auth"
	"go-wind-oa/pkg/oss"
)

func newServerTestCtx(cfg *conf.Bootstrap) *bootstrap.Context {
	return bootstrap.NewContextWithParam(context.Background(), nil, cfg, log.DefaultLogger)
}

type stubApiAuditClient struct {
	auditV1.ApiAuditLogServiceClient
	called int
}

func (s *stubApiAuditClient) Create(context.Context, *auditV1.CreateApiAuditLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	s.called++
	return &emptypb.Empty{}, nil
}

type stubLoginAuditClient struct {
	auditV1.LoginAuditLogServiceClient
	called int
}

func (s *stubLoginAuditClient) Create(context.Context, *auditV1.CreateLoginAuditLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	s.called++
	return &emptypb.Empty{}, nil
}

type stubFileServiceClient struct {
	storageV1.FileServiceClient
	createResp *storageV1.File
	createErr  error
	getResp    *storageV1.File
	getErr     error
}

func (s *stubFileServiceClient) Create(context.Context, *storageV1.CreateFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	if s.createErr != nil {
		return nil, s.createErr
	}
	if s.createResp != nil {
		return s.createResp, nil
	}
	return &storageV1.File{Id: trans.Ptr(int64(42))}, nil
}

func (s *stubFileServiceClient) Get(context.Context, *storageV1.GetFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.getResp, nil
}

// --- Minimal fake S3/MinIO server for offline FileTransfer HTTP handler tests ---

type fakeS3Object struct {
	data        []byte
	contentType string
	modTime     time.Time
}

type fakeS3Server struct {
	mu      sync.Mutex
	buckets map[string]bool
	objects map[string]fakeS3Object
	server  *httptest.Server
}

func newFakeS3Server(t *testing.T) (*fakeS3Server, *oss.MinIOClient) {
	t.Helper()
	f := &fakeS3Server{
		buckets: map[string]bool{},
		objects: map[string]fakeS3Object{},
	}
	f.server = httptest.NewServer(nethttp.HandlerFunc(f.serve))
	t.Cleanup(f.server.Close)

	u, err := url.Parse(f.server.URL)
	require.NoError(t, err)

	cli := oss.NewMinIoClient(&conf.Bootstrap{
		Oss: &conf.OSS{
			Minio: &conf.OSS_MinIO{
				Endpoint:     u.Host,
				UploadHost:   u.Host,
				DownloadHost: u.Host,
				AccessKey:    "test-ak",
				SecretKey:    "test-sk",
				UseSsl:       false,
			},
		},
	}, log.DefaultLogger)
	return f, cli
}

func decodeAWSChunked(raw []byte) []byte {
	var out bytes.Buffer
	br := bufio.NewReader(bytes.NewReader(raw))
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			break
		}
		line = strings.TrimSpace(line)
		if idx := strings.IndexByte(line, ';'); idx >= 0 {
			line = line[:idx]
		}
		n, err := strconv.ParseInt(line, 16, 64)
		if err != nil || n == 0 {
			break
		}
		chunk := make([]byte, n)
		if _, err := io.ReadFull(br, chunk); err != nil {
			break
		}
		out.Write(chunk)
		_, _ = br.ReadString('\n')
	}
	return out.Bytes()
}

func (f *fakeS3Server) serve(w nethttp.ResponseWriter, r *nethttp.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/")
	parts := strings.SplitN(trimmed, "/", 2)
	bucket := parts[0]
	key := ""
	if len(parts) == 2 {
		key = parts[1]
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	switch r.Method {
	case nethttp.MethodHead:
		if key == "" {
			if f.buckets[bucket] {
				w.WriteHeader(nethttp.StatusOK)
				return
			}
			w.WriteHeader(nethttp.StatusNotFound)
			return
		}
		obj, ok := f.objects[bucket+"/"+key]
		if !ok {
			w.WriteHeader(nethttp.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", obj.contentType)
		w.Header().Set("Content-Length", strconv.Itoa(len(obj.data)))
		w.Header().Set("ETag", `"fake-etag"`)
		w.Header().Set("Last-Modified", obj.modTime.UTC().Format(nethttp.TimeFormat))
		w.WriteHeader(nethttp.StatusOK)
	case nethttp.MethodPut:
		if key == "" {
			f.buckets[bucket] = true
			w.WriteHeader(nethttp.StatusOK)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		if strings.Contains(r.Header.Get("X-Amz-Content-Sha256"), "STREAMING-") ||
			strings.Contains(r.Header.Get("Content-Encoding"), "aws-chunked") {
			raw = decodeAWSChunked(raw)
		}
		f.objects[bucket+"/"+key] = fakeS3Object{
			data:        raw,
			contentType: r.Header.Get("Content-Type"),
			modTime:     time.Now(),
		}
		w.Header().Set("ETag", `"fake-etag"`)
		w.WriteHeader(nethttp.StatusOK)
	case nethttp.MethodGet:
		if r.URL.Query().Has("location") {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = fmt.Fprint(w, `<LocationConstraint xmlns="http://s3.amazonaws.com/doc/2006-03-01/">us-east-1</LocationConstraint>`)
			return
		}
		obj, ok := f.objects[bucket+"/"+key]
		if !ok {
			w.WriteHeader(nethttp.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", obj.contentType)
		w.Header().Set("Content-Length", strconv.Itoa(len(obj.data)))
		w.Header().Set("ETag", `"fake-etag"`)
		w.Header().Set("Last-Modified", obj.modTime.UTC().Format(nethttp.TimeFormat))
		w.WriteHeader(nethttp.StatusOK)
		_, _ = w.Write(obj.data)
	case nethttp.MethodDelete:
		delete(f.objects, bucket+"/"+key)
		w.WriteHeader(nethttp.StatusNoContent)
	default:
		w.WriteHeader(nethttp.StatusMethodNotAllowed)
	}
}

// --- Server constructors & middleware tests ---

func TestNewGrpcMiddlewareAndServer(t *testing.T) {
	ctxNil := newServerTestCtx(nil)
	ms := NewGrpcMiddleware(ctxNil)
	assert.Len(t, ms, 2)

	srv, err := NewGrpcServer(ctxNil, ms)
	require.NoError(t, err)
	assert.Nil(t, srv)

	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Grpc: &conf.Server_GRPC{
				Addr: "127.0.0.1:0",
			},
		},
	}
	srv, err = NewGrpcServer(newServerTestCtx(cfg), ms)
	require.NoError(t, err)
	require.NotNil(t, srv)
}

func TestNewSseServer(t *testing.T) {
	svc := service.NewInternalMessageService(
		newServerTestCtx(nil),
		nil, nil, nil, nil, nil,
		authenticationV1.ClientType_admin,
	)

	assert.Nil(t, NewSseServer(newServerTestCtx(nil), svc))

	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Sse: &conf.Server_SSE{
				Addr: "127.0.0.1:0",
			},
		},
	}
	srv := NewSseServer(newServerTestCtx(cfg), svc)
	require.NotNil(t, srv)
}

func TestNewRestMiddlewareAndServer(t *testing.T) {
	checker := &stubAccessTokenChecker{validToken: "tok"}
	apiAudit := &stubApiAuditClient{}
	loginAudit := &stubLoginAuditClient{}

	ms := NewRestMiddleware(newServerTestCtx(nil), checker, noop.State{}, apiAudit, loginAudit)
	assert.NotEmpty(t, ms)

	// Nil config returns nil server.
	assert.Nil(t, NewRestServer(
		newServerTestCtx(nil), ms, checker,
		nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil,
		nil, nil,
		nil, nil, nil,
		nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
	))

	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Rest: &conf.Server_REST{
				Addr:          "127.0.0.1:0",
				EnableSwagger: true,
			},
		},
	}
	srv := NewRestServer(
		newServerTestCtx(cfg), ms, checker,
		nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil,
		nil, nil,
		nil, nil, nil,
		nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
	)
	require.NotNil(t, srv)
}

// --- FileTransfer HTTP handler tests ---

func newTestFileTransferHTTPServer(t *testing.T, svc *service.FileTransferService) *kratoshttp.Server {
	t.Helper()
	injectAuth := func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			ctx = auth.NewContext(ctx, &authenticationV1.UserTokenPayload{
				UserId:   10,
				TenantId: trans.Ptr(int64(1)),
			})
			return handler(ctx, req)
		}
	}
	srv := kratoshttp.NewServer(kratoshttp.Middleware(injectAuth))
	registerFileTransferServiceHandler(srv, svc)
	return srv
}

func makeMultipartUploadRequest(t *testing.T, method, target, fileName string, content []byte, fields map[string]string) *nethttp.Request {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		require.NoError(t, mw.WriteField(k, v))
	}
	part, err := mw.CreateFormFile("file", fileName)
	require.NoError(t, err)
	_, err = part.Write(content)
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	req := httptest.NewRequest(method, target, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func TestFileTransfer_Upload(t *testing.T) {
	_, mc := newFakeS3Server(t)
	fileCli := &stubFileServiceClient{
		createResp: &storageV1.File{Id: trans.Ptr(int64(99))},
	}
	svc := service.NewFileTransferService(newServerTestCtx(nil), mc, fileCli)
	srv := newTestFileTransferHTTPServer(t, svc)

	t.Run("POST multipart with full meta", func(t *testing.T) {
		req := makeMultipartUploadRequest(t, nethttp.MethodPost, "/admin/v1/file/upload", "orig.txt", []byte("hello world"), map[string]string{
			"sourceFileName": "custom.txt",
			"mime":           "text/plain",
			"size":           "11",
			"storageObject":  `{"bucketName":"files","objectName":"docs/custom.txt"}`,
		})
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.Equal(t, nethttp.StatusOK, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"99"`)
	})

	t.Run("PUT multipart with defaults and storageObject", func(t *testing.T) {
		req := makeMultipartUploadRequest(t, nethttp.MethodPut, "/admin/v1/file/upload", "auto.txt", []byte("abcde"), map[string]string{
			"storageObject": `{"bucketName":"files"}`,
		})
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.Equal(t, nethttp.StatusOK, rec.Code, rec.Body.String())
	})

	t.Run("POST multipart invalid storageObject JSON", func(t *testing.T) {
		req := makeMultipartUploadRequest(t, nethttp.MethodPost, "/admin/v1/file/upload", "bad.txt", []byte("abc"), map[string]string{
			"storageObject": `{invalid-json`,
		})
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.NotEqual(t, nethttp.StatusOK, rec.Code)
	})

	t.Run("POST non-multipart falls back to Bind", func(t *testing.T) {
		req := httptest.NewRequest(nethttp.MethodPost, "/admin/v1/file/upload", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.NotEqual(t, nethttp.StatusOK, rec.Code)
	})

	t.Run("POST non-multipart invalid JSON", func(t *testing.T) {
		req := httptest.NewRequest(nethttp.MethodPost, "/admin/v1/file/upload", strings.NewReader(`{bad`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.NotEqual(t, nethttp.StatusOK, rec.Code)
	})
}

func TestFileTransfer_Download(t *testing.T) {
	fakeS3, mc := newFakeS3Server(t)
	payload := []byte("0123456789ABCDEF")
	fakeS3.mu.Lock()
	fakeS3.buckets["files"] = true
	fakeS3.objects["files/docs/sample.txt"] = fakeS3Object{
		data:        payload,
		contentType: "text/plain",
		modTime:     time.Now(),
	}
	fakeS3.objects["files/docs/empty.txt"] = fakeS3Object{
		data:        []byte{},
		contentType: "text/plain",
		modTime:     time.Now(),
	}
	fakeS3.mu.Unlock()

	fileCli := &stubFileServiceClient{
		getResp: &storageV1.File{
			Id:            trans.Ptr(int64(1)),
			TenantId:      trans.Ptr(int64(1)),
			BucketName:    trans.Ptr("files"),
			FileDirectory: trans.Ptr("docs/"),
			SaveFileName:  trans.Ptr("sample.txt"),
			FileName:      trans.Ptr("sample.txt"),
		},
	}
	svc := service.NewFileTransferService(newServerTestCtx(nil), mc, fileCli)
	srv := newTestFileTransferHTTPServer(t, svc)

	t.Run("full 200 download", func(t *testing.T) {
		req := httptest.NewRequest(nethttp.MethodGet, "/admin/v1/file/download?fileId=1", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.Equal(t, nethttp.StatusOK, rec.Code)
		assert.Equal(t, payload, rec.Body.Bytes())
		assert.Equal(t, "bytes", rec.Header().Get("Accept-Ranges"))
		assert.Contains(t, rec.Header().Get("Content-Disposition"), "attachment;")
	})

	t.Run("custom disposition", func(t *testing.T) {
		req := httptest.NewRequest(nethttp.MethodGet, "/admin/v1/file/download?fileId=1&disposition=inline", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.Equal(t, nethttp.StatusOK, rec.Code)
		assert.Equal(t, "inline", rec.Header().Get("Content-Disposition"))
	})

	t.Run("range partial content", func(t *testing.T) {
		req := httptest.NewRequest(nethttp.MethodGet, "/admin/v1/file/download?fileId=1", nil)
		req.Header.Set("Range", "bytes=2-5")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.Equal(t, nethttp.StatusPartialContent, rec.Code)
		assert.Equal(t, []byte("2345"), rec.Body.Bytes())
		assert.Equal(t, "bytes 2-5/16", rec.Header().Get("Content-Range"))
	})

	t.Run("range open-ended", func(t *testing.T) {
		req := httptest.NewRequest(nethttp.MethodGet, "/admin/v1/file/download?fileId=1", nil)
		req.Header.Set("Range", "bytes=12-")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.Equal(t, nethttp.StatusPartialContent, rec.Code)
		assert.Equal(t, []byte("CDEF"), rec.Body.Bytes())
	})

	t.Run("range end clamped", func(t *testing.T) {
		req := httptest.NewRequest(nethttp.MethodGet, "/admin/v1/file/download?fileId=1", nil)
		req.Header.Set("Range", "bytes=14-999")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.Equal(t, nethttp.StatusPartialContent, rec.Code)
		assert.Equal(t, []byte("EF"), rec.Body.Bytes())
	})

	t.Run("range not satisfiable 416", func(t *testing.T) {
		req := httptest.NewRequest(nethttp.MethodGet, "/admin/v1/file/download?fileId=1", nil)
		req.Header.Set("Range", "bytes=100-")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.Equal(t, nethttp.StatusRequestedRangeNotSatisfiable, rec.Code)
	})

	t.Run("range invalid header format", func(t *testing.T) {
		req := httptest.NewRequest(nethttp.MethodGet, "/admin/v1/file/download?fileId=1", nil)
		req.Header.Set("Range", "bytes=invalid")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.Equal(t, nethttp.StatusBadRequest, rec.Code)
	})

	t.Run("range invalid start", func(t *testing.T) {
		req := httptest.NewRequest(nethttp.MethodGet, "/admin/v1/file/download?fileId=1", nil)
		req.Header.Set("Range", "bytes=abc-2")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.Equal(t, nethttp.StatusBadRequest, rec.Code)
	})

	t.Run("range invalid end", func(t *testing.T) {
		req := httptest.NewRequest(nethttp.MethodGet, "/admin/v1/file/download?fileId=1", nil)
		req.Header.Set("Range", "bytes=5-2")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.Equal(t, nethttp.StatusBadRequest, rec.Code)
	})

	t.Run("empty file", func(t *testing.T) {
		fileCli.getResp = &storageV1.File{
			Id:            trans.Ptr(int64(2)),
			TenantId:      trans.Ptr(int64(1)),
			BucketName:    trans.Ptr("files"),
			FileDirectory: trans.Ptr("docs/"),
			SaveFileName:  trans.Ptr("empty.txt"),
			FileName:      trans.Ptr("empty.txt"),
		}
		req := httptest.NewRequest(nethttp.MethodGet, "/admin/v1/file/download?fileId=2", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.Equal(t, nethttp.StatusOK, rec.Code)
	})

	t.Run("service error", func(t *testing.T) {
		fileCli.getErr = errors.New("not found")
		req := httptest.NewRequest(nethttp.MethodGet, "/admin/v1/file/download?fileId=999", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		assert.NotEqual(t, nethttp.StatusOK, rec.Code)
	})
}
