package services

import constants "01-basic-api-calling/contants"

// Service reports whether the server is up.
type Service struct{}

// NewService returns a health service.
func NewService() (*Service, error) {
	return &Service{}, nil
}

// Status returns the current server status.
func (s *Service) Status() string {
	return constants.HealthStatus
}
