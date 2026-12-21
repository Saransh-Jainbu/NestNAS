package server

import (
	"io"
	"net/http"
	"sync"
)

// The share lock keeps a request's grant lookup and its filesystem change in step: it stops an
// owner's rename or move from slipping in between "which folder does this grant mean" and
// "open that folder". It must not be held for the transfer itself. A recipient streaming a big
// file would otherwise block the owner's rename, delete and move until the download ended.
//
// releaseOnce wraps one lock holder so the lock is let go when the transfer starts (the first
// byte of the response, or the first read of the request body) and, at the latest, when the
// handler returns.
type releaseOnce struct {
	once sync.Once
	fn   func()
}

func (r *releaseOnce) release() { r.once.Do(r.fn) }

// lockedWriter lets go of the lock on the first header or body write.
type lockedWriter struct {
	http.ResponseWriter
	lock *releaseOnce
}

func (w *lockedWriter) WriteHeader(code int) {
	w.lock.release()
	w.ResponseWriter.WriteHeader(code)
}

func (w *lockedWriter) Write(p []byte) (int, error) {
	w.lock.release()
	return w.ResponseWriter.Write(p)
}

// ReadFrom keeps the sendfile fast path for large downloads.
func (w *lockedWriter) ReadFrom(r io.Reader) (int64, error) {
	w.lock.release()
	if rf, ok := w.ResponseWriter.(io.ReaderFrom); ok {
		return rf.ReadFrom(r)
	}
	return io.Copy(struct{ io.Writer }{w.ResponseWriter}, r)
}

func (w *lockedWriter) Flush() {
	w.lock.release()
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap lets http.ResponseController reach the real writer.
func (w *lockedWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// lockedBody lets go of the lock on the first read of an upload.
type lockedBody struct {
	io.ReadCloser
	lock *releaseOnce
}

func (b *lockedBody) Read(p []byte) (int, error) {
	b.lock.release()
	return b.ReadCloser.Read(p)
}

// streaming wraps w and r so that lock is released when the transfer begins.
func streaming(w http.ResponseWriter, r *http.Request, lock *releaseOnce) (http.ResponseWriter, *http.Request) {
	if r.Body != nil {
		r.Body = &lockedBody{ReadCloser: r.Body, lock: lock}
	}
	return &lockedWriter{ResponseWriter: w, lock: lock}, r
}
