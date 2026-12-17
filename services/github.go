package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/MymyBelles/Cyber_Repo/models"
)

const GitHubAPIURL = "https://api.github.com"

var githubClient = &http.Client{
	Timeout: 10 * time.Second,
}

func fetchGitHub(endpoint string, target any) error {
	if err := checkRateLimit(); err != nil {
		return err
	}

	url := GitHubAPIURL + endpoint

	req, err := http.NewRequest(http.MethodGet, url, nil)

	if err != nil {
		return fmt.Errorf("erreur de création de la requête : %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "CyberRepo")

	resp, err := githubClient.Do(req)

	if err != nil {
		return fmt.Errorf("erreur de connexion à GitHub : %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		apiError := newGitHubAPIErrorWithHeaders(
			resp.StatusCode,
			resp.Header,
		)

		if apiError.RateLimitExceeded {
			blockRateLimit(apiError.RateLimit)
		}

		return apiError
	}

	rateLimit := parseRateLimit(resp.Header)

	if rateLimit.Remaining == 0 {
		blockRateLimit(rateLimit)
	}

	err = json.NewDecoder(resp.Body).Decode(target)

	if err != nil {
		return fmt.Errorf("erreur de décodage JSON : %w", err)
	}

	return nil
}

func GetRepositories(org string) ([]models.Repository, error) {
	var repositories []models.Repository

	const perPage = 100

	for page := 1; ; page++ {
		var pageRepositories []models.Repository

		endpoint := fmt.Sprintf(
			"/orgs/%s/repos?per_page=%d&page=%d",
			url.PathEscape(org),
			perPage,
			page,
		)

		err := fetchGitHub(endpoint, &pageRepositories)

		if err != nil {
			return nil, err
		}

		repositories = append(repositories, pageRepositories...)

		if len(pageRepositories) < perPage {
			break
		}
	}

	return repositories, nil
}

func GetRepository(owner string, repo string) (models.Repository, error) {
	var repository models.Repository

	endpoint := fmt.Sprintf(
		"/repos/%s/%s",
		url.PathEscape(owner),
		url.PathEscape(repo),
	)

	err := fetchGitHub(endpoint, &repository)

	if err != nil {
		return models.Repository{}, err
	}

	return repository, nil
}

func GetLanguages(owner string, repo string) (map[string]int, error) {
	var languages map[string]int

	endpoint := fmt.Sprintf(
		"/repos/%s/%s/languages",
		url.PathEscape(owner),
		url.PathEscape(repo),
	)

	err := fetchGitHub(endpoint, &languages)

	if err != nil {
		return nil, err
	}

	return languages, nil
}
