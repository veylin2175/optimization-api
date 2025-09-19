package handlers

import (
	"net/http"
	"strconv"
)

type Response struct {
	Result int `json:"result"`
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

	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write([]byte(`{"result":` + strconv.Itoa(a+b) + `}`))
	if err != nil {
		return
	}
}
