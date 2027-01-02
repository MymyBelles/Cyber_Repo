package services

import (
	"sync"
	"time"

	"github.com/MymyBelles/Cyber_Repo/models"
)

const (
	cacheDuration      = 30 * time.Minute
	cacheRetryDuration = 1 * time.Minute
)

// repositoryCache représente les données conservées
// en mémoire pour une organisation.
type repositoryCache struct {
	Repositories []models.Repository
	UpdatedAt    time.Time
	ExpiresAt    time.Time
	RetryAt      time.Time
}

// RepositoryCacheResult contient les dépôts récupérés
// ainsi que les informations sur leur fraîcheur.
type RepositoryCacheResult struct {
	Repositories []models.Repository
	IsStale      bool
	UpdatedAt    time.Time
}

var cache = make(map[string]repositoryCache)

var cacheMutex sync.Mutex

// cloneRepositories protège les données originales
// du cache contre les modifications extérieures.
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

// buildCacheResult construit une copie des données
// accompagnée de leur état de fraîcheur.
func buildCacheResult(
	cached repositoryCache,
	isStale bool,
) RepositoryCacheResult {
	return RepositoryCacheResult{
		Repositories: cloneRepositories(cached.Repositories),
		IsStale:      isStale,
		UpdatedAt:    cached.UpdatedAt,
	}
}

// GetCachedRepositoriesWithStatus récupère les dépôts
// et utilise le dernier cache disponible si l'API échoue.
func GetCachedRepositoriesWithStatus(
	org string,
) (RepositoryCacheResult, error) {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	now := time.Now()

	cached, exists := cache[org]

	// Cas 1 : le cache est encore valide.
	if exists && now.Before(cached.ExpiresAt) {
		return buildCacheResult(cached, false), nil
	}

	// Cas 2 : une actualisation a récemment échoué.
	// On évite de solliciter immédiatement l'API.
	if exists && now.Before(cached.RetryAt) {
		return buildCacheResult(cached, true), nil
	}

	// Cas 3 : tentative de récupération auprès de GitHub.
	repositories, err := GetRepositories(org)

	if err != nil {

		// Un ancien cache existe : mode de secours.
		if exists {
			cached.RetryAt = time.Now().Add(cacheRetryDuration)

			cache[org] = cached

			return buildCacheResult(cached, true), nil
		}

		// Aucun cache disponible : transmission de l'erreur.
		return RepositoryCacheResult{}, err
	}

	// Cas 4 : actualisation réussie.
	updatedAt := time.Now()

	updatedCache := repositoryCache{
		Repositories: repositories,
		UpdatedAt:    updatedAt,
		ExpiresAt:    updatedAt.Add(cacheDuration),
	}

	cache[org] = updatedCache

	return buildCacheResult(updatedCache, false), nil
}

// GetCachedRepositories conserve la compatibilité
// avec les fonctionnalités existantes de CyberRepo.
func GetCachedRepositories(org string) ([]models.Repository, error) {
	result, err := GetCachedRepositoriesWithStatus(org)

	if err != nil {
		return nil, err
	}

	return result.Repositories, nil
}
