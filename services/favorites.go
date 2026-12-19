package services

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/MymyBelles/Cyber_Repo/models"
)

type FavoriteStore struct {
	path  string
	mutex sync.Mutex
}

func NewFavoriteStore(path string) *FavoriteStore {
	return &FavoriteStore{
		path: path,
	}
}

func (store *FavoriteStore) load() ([]models.Repository, error) {

	data, err := os.ReadFile(store.path)

	if errors.Is(err, os.ErrNotExist) {
		return []models.Repository{}, nil
	}

	if err != nil {
		return nil, err
	}

	favorites := make([]models.Repository, 0)

	err = json.Unmarshal(data, &favorites)

	if err != nil {
		return nil, err
	}

	if favorites == nil {
		favorites = []models.Repository{}
	}

	return favorites, nil
}

func (store *FavoriteStore) save(
	favorites []models.Repository,
) error {

	data, err := json.MarshalIndent(favorites, "", "    ")

	if err != nil {
		return err
	}

	directory := filepath.Dir(store.path)

	err = os.MkdirAll(directory, 0755)

	if err != nil {
		return err
	}

	file, err := os.CreateTemp(
		directory,
		".favorites-*.tmp",
	)

	if err != nil {
		return err
	}

	defer os.Remove(file.Name())

	_, err = file.Write(data)

	closeErr := file.Close()

	if err != nil {
		return err
	}

	if closeErr != nil {
		return closeErr
	}

	return os.Rename(file.Name(), store.path)
}

func (store *FavoriteStore) List() ([]models.Repository, error) {

	store.mutex.Lock()
	defer store.mutex.Unlock()

	return store.load()
}

func (store *FavoriteStore) Add(
	repository models.Repository,
) error {

	store.mutex.Lock()
	defer store.mutex.Unlock()

	if repository.ID <= 0 {
		return errors.New("identifiant de depot invalide")
	}

	favorites, err := store.load()

	if err != nil {
		return err
	}

	for _, favorite := range favorites {

		if favorite.ID == repository.ID {
			return nil
		}
	}

	favorites = append(favorites, repository)

	return store.save(favorites)
}

func (store *FavoriteStore) Remove(id int64) error {

	store.mutex.Lock()
	defer store.mutex.Unlock()

	favorites, err := store.load()

	if err != nil {
		return err
	}

	for i, favorite := range favorites {

		if favorite.ID == id {

			favorites = append(
				favorites[:i],
				favorites[i+1:]...,
			)

			return store.save(favorites)
		}
	}

	return nil
}
