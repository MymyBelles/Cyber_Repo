package services

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/MymyBelles/Cyber_Repo/models"
)

func newTestFavoriteStore(t *testing.T) *FavoriteStore {

	t.Helper()

	path := filepath.Join(
		t.TempDir(),
		"favorites.json",
	)

	return NewFavoriteStore(path)
}

func TestFavoritesEmpty(t *testing.T) {

	store := newTestFavoriteStore(t)

	favorites, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(favorites) != 0 {
		t.Fatal("La liste devrait etre vide")
	}
}

func TestFavoritesAdd(t *testing.T) {

	store := newTestFavoriteStore(t)

	repository := models.Repository{
		ID:   1,
		Name: "EnDe",
	}

	if err := store.Add(repository); err != nil {
		t.Fatal(err)
	}

	favorites, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(favorites) != 1 ||
		favorites[0].Name != "EnDe" {

		t.Fatal("Ajout incorrect")
	}
}

func TestFavoritesDuplicate(t *testing.T) {

	store := newTestFavoriteStore(t)

	repository := models.Repository{
		ID:   1,
		Name: "EnDe",
	}

	for i := 0; i < 2; i++ {

		if err := store.Add(repository); err != nil {
			t.Fatal(err)
		}
	}

	favorites, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(favorites) != 1 {
		t.Fatal("Un doublon a ete enregistre")
	}
}

func TestFavoritesRemove(t *testing.T) {

	store := newTestFavoriteStore(t)

	for i := 1; i <= 2; i++ {

		err := store.Add(models.Repository{
			ID: int64(i),
		})

		if err != nil {
			t.Fatal(err)
		}
	}

	if err := store.Remove(1); err != nil {
		t.Fatal(err)
	}

	favorites, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(favorites) != 1 ||
		favorites[0].ID != 2 {

		t.Fatal("Suppression incorrecte")
	}
}

func TestFavoritesRemoveUnknown(t *testing.T) {

	store := newTestFavoriteStore(t)

	if err := store.Remove(999); err != nil {
		t.Fatal(err)
	}
}

func TestFavoritesPersistence(t *testing.T) {

	store := newTestFavoriteStore(t)

	err := store.Add(models.Repository{
		ID:   1,
		Name: "EnDe",
	})

	if err != nil {
		t.Fatal(err)
	}

	newStore := NewFavoriteStore(store.path)

	favorites, err := newStore.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(favorites) != 1 ||
		favorites[0].Name != "EnDe" {

		t.Fatal("Persistance incorrecte")
	}

	t.Log("Favori retrouve depuis le fichier JSON")
}

func TestFavoritesInvalidID(t *testing.T) {

	store := newTestFavoriteStore(t)

	err := store.Add(models.Repository{
		ID: 0,
	})

	if err == nil {
		t.Fatal("Un identifiant invalide doit etre refuse")
	}
}

func TestFavoritesCorruptedJSON(t *testing.T) {

	store := newTestFavoriteStore(t)

	err := os.WriteFile(
		store.path,
		[]byte("JSON invalide"),
		0600,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = store.List()

	if err == nil {
		t.Fatal("Une erreur JSON etait attendue")
	}

	err = store.Add(models.Repository{ID: 1})

	if err == nil {
		t.Fatal("Le fichier corrompu ne doit pas etre ecrase")
	}
}

func TestFavoritesConcurrentAccess(t *testing.T) {

	store := newTestFavoriteStore(t)

	var group sync.WaitGroup

	for i := 1; i <= 10; i++ {

		group.Add(1)

		go func(id int64) {

			defer group.Done()

			err := store.Add(models.Repository{
				ID: id,
			})

			if err != nil {
				t.Error(err)
			}

		}(int64(i))
	}

	group.Wait()

	favorites, err := store.List()

	if err != nil {
		t.Fatal(err)
	}

	if len(favorites) != 10 {
		t.Fatal("Des favoris ont ete perdus")
	}

	t.Log("Dix favoris enregistres simultanement")
}
