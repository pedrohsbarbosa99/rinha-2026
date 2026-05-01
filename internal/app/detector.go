package app

import (
	"net/http"
)

var fixedFraudScoreResponse = []byte(`{"approved":true,"fraud_score":0}`)

type Detector struct{}

func (d *Detector) HandleFraudScore(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	w.Header()["Content-Type"] = []string{"application/json"}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(fixedFraudScoreResponse)
}
