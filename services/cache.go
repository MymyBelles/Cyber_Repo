package services

import (
	"sync"
	"time"

	"github.com/MymyBelles/Cyber_Repo/models"
)

const cacheDuration = 30 * time.Minute

type repositoryCache struct {
	Repositories []models.Repository
	ExpiresAt    time.Time
}

var cache = make(map[string]repositoryCache)

var cacheMutex sync.Mutex

func cloneRepositories(repositories []models.Repository) []models.Repository {
	cloned := make([]models.Repository, len(repositories))

	copy(cloned, repositories)

	for i := range cloned {
		if repositories[i].License != nil {
			license := *repositories[i].License
			cloned[i].License = &license
		}
	}

	return cloned
}

func GetCachedRepositories(org string) ([]models.Repository, error) {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	cached, exists := cache[org]

	if exists && time.Now().Before(cached.ExpiresAt) {
		return cloneRepositories(cached.Repositories), nil
	}

	repositories, err := GetRepositories(org)

	if err != nil {
		return nil, err
	}

	cache[org] = repositoryCache{
		Repositories: repositories,
		ExpiresAt:    time.Now().Add(cacheDuration),
	}

	return cloneRepositories(repositories), nil
}
