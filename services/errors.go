package services

import (
	"fmt"
	"net/http"
)

type GitHubAPIError struct {
	StatusCode        int
	Message           string
	RateLimitExceeded bool
	RateLimit         RateLimitInfo
}

func (e *GitHubAPIError) Error() string {
	return fmt.Sprintf(
		"GitHub API : HTTP %d - %s",
		e.StatusCode,
		e.Message,
	)
}

func newGitHubAPIError(statusCode int) *GitHubAPIError {
	var message string

	switch statusCode {
	case http.StatusBadRequest:
		message = "Requête incorrecte"

	case http.StatusUnauthorized:
		message = "Authentification nécessaire ou invalide"

	case http.StatusForbidden:
		message = "Accès interdit ou limite API atteinte"

	case http.StatusNotFound:
		message = "Ressource GitHub introuvable"

	case http.StatusTooManyRequests:
		message = "Limite de requêtes API atteinte"

	default:
		if statusCode >= 500 && statusCode <= 599 {
			message = "Service GitHub temporairement indisponible"
		} else {
			message = "Erreur inattendue de l'API GitHub"
		}
	}

	return &GitHubAPIError{
		StatusCode: statusCode,
		Message:    message,
		RateLimit:  parseRateLimit(nil),
	}
}

func newGitHubAPIErrorWithHeaders(statusCode int, headers http.Header) *GitHubAPIError {
	apiError := newGitHubAPIError(statusCode)

	apiError.RateLimit = parseRateLimit(headers)

	apiError.RateLimitExceeded = isRateLimitExceeded(
		statusCode,
		apiError.RateLimit,
	)

	if apiError.RateLimitExceeded {
		apiError.Message = "Limite de requêtes API atteinte"
	}

	return apiError
}
