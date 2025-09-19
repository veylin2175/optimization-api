package handlers

import (
	"net/http"
	"strconv"
	"sync"
)

type Response struct {
	Result int `json:"result"`
}

var bufferPool = sync.Pool{
	New: func() interface{} {
		return make([]byte, 0, 1024)
	},
}

func AddHandler(w http.ResponseWriter, r *http.Request) {
	a, err := strconv.Atoi(r.URL.Query().Get("a"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_, err = w.Write([]byte("Invalid parameter 'a'"))
		if err != nil {
			return
		}
		return
	}

	b, err := strconv.Atoi(r.URL.Query().Get("b"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_, err = w.Write([]byte("Invalid parameter 'b'"))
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
	_, err = w.Write(buf)
	if err != nil {
		return
	}
}
