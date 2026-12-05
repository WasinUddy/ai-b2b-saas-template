package model

// @Router /sneaky [get] // want `no-comments`
type HealthStatus struct {
	Status string
	Code   string `json:"code"` // want `model-no-wire-tags`
}
