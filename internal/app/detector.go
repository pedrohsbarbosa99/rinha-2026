package app

import (
	"io"
	"net/http"
)

const fixedFraudScoreResponse = `{"approved":true,"fraud_score":0}`

type Detector struct{}

func (d *Detector) HandleFraudScore(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	_, _ = io.Copy(io.Discard, r.Body)

	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(fixedFraudScoreResponse))
}
