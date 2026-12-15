# CyberRepo

## Présentation du projet

CyberRepo est une bibliothèque numérique consacrée
aux ressources open source de cybersécurité.

Ce site web est développé dans le cadre du projet
individuel DataDex en Bachelor 1.

## Objectifs

- Découvrir des projets open source de cybersécurité.
- Consulter les informations détaillées des dépôts.
- Rechercher et filtrer les ressources.
- Faciliter la découverte des outils de cybersécurité.
- Enregistrer des ressources dans une liste de favoris.

## Technologies utilisées

- Go (Golang)
- HTML5
- CSS3
- Git et GitHub
- GitHub REST API
- Postman pour les tests API

Le projet utilisera uniquement les bibliothèques
standards de Go, sans JavaScript.

## API utilisée

GitHub REST API

Documentation officielle :
https://docs.github.com/fr/rest

### Endpoints prévus

| Méthode | Endpoint | Description |
|---|---|---|
| GET | /orgs/{org}/repos | Récupérer une collection de dépôts |
| GET | /repos/{owner}/{repo} | Récupérer les détails d'un dépôt |
| GET | /repos/{owner}/{repo}/languages | Récupérer les langages utilisés |

L'organisation OWASP constituera la collection
initiale de ressources.

## Fonctionnalités obligatoires

- [ ] FT1 - Recherche par nom et description.
- [ ] FT2 - Filtres cumulables par langage, nombre
      minimum d'étoiles et état archivé.
- [ ] FT3 - Pagination personnalisable (10, 20, 30).
- [ ] FT4 - Favoris persistants dans un fichier JSON
      partagé entre tous les visiteurs.

## Pages prévues

- [ ] Accueil
- [ ] Catalogue
- [ ] Fiche détaillée
- [ ] Recherche
- [ ] Favoris
- [ ] À propos
- [ ] Pages d'erreur

## Identité graphique

Cyber Intelligence et Cyber Dark.

L'interface sera inspirée des tableaux de bord
professionnels de cybersécurité.

### Palette de couleurs

| Élément | Couleur |
|---|---|
| Fond principal | #080F1C |
| Cartes | #111D2E |
| Vert émeraude | #39E5AF |
| Bleu électrique | #6399FF |
| Or | #E9C85A |
| Violet | #B28AFF |

## Installation

### Prérequis

- Go
- Git
- Un navigateur web
- Une connexion Internet pour accéder à l'API

### Clonage du dépôt

```bash
git clone https://github.com/MymyBelles/Cyber_Repo.git
cd Cyber_Repo
```

### Lancement

Le serveur Go est en cours de développement.
Les instructions de lancement seront complétées
après son implémentation.

## Routes

Cette section sera complétée progressivement
lors de la création des routes du serveur.

## Méthode de développement

- Une branche par fonctionnalité.
- Un commit par modification cohérente.
- Respect des Conventional Commits.
- Push réguliers vers GitHub.
- Validation avant fusion dans main.
- Priorité aux fonctionnalités obligatoires.

## État du projet

Projet en cours de développement.

## Auteur

MymyBelles

Projet individuel DataDex - Bachelor 1
2026-2027