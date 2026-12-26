package core

import "sync/atomic"

var progressFunc atomic.Pointer[func(done, total int64)]

func SetProgress(f func(done, total int64)) {
	if f == nil {
		progressFunc.Store(nil)
		return
	}
	progressFunc.Store(&f)
}

func Progress(done, total int64) {
	f := progressFunc.Load()
	if f != nil {
		(*f)(done, total)
	}
}
