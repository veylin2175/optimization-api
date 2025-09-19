package handlers

import (
	"net/http"
	"strconv"
	"sync"
)

var bufferPool = sync.Pool{
	New: func() interface{} {
		return make([]byte, 0, 1024)
	},
}

func fastAtoi(s string) (int, bool) {
	var n int
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0, false
		}
		n = n*10 + int(ch-'0')
	}
	return n, true
}

func AddHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	aStr := query.Get("a")
	bStr := query.Get("b")

	a, ok := fastAtoi(aStr)
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		_, err := w.Write([]byte("Invalid parameter 'a'"))
		if err != nil {
			return
		}
		return
	}

	b, ok := fastAtoi(bStr)
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		_, err := w.Write([]byte("Invalid parameter 'b'"))
		if err != nil {
			return
		}
		return
	}

	buf := bufferPool.Get().([]byte)[:0]
	defer bufferPool.Put(buf)

	buf = append(buf, `{"result":`...)
	buf = strconv.AppendInt(buf, int64(a+b), 10)
	buf = append(buf, '}')

	w.Header().Set("Content-Type", "application/json")
	_, err := w.Write(buf)
	if err != nil {
		return
	}
}
