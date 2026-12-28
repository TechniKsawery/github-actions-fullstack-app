# Go + Docker + GitHub Actions

[![CI](https://github.com/TechniKsawery/github-actions-fullstack-app/actions/workflows/ci.yml/badge.svg)](https://github.com/TechniKsawery/github-actions-fullstack-app/actions/workflows/ci.yml)

Ćwiczenie z konteneryzacji i CI/CD: mały serwer HTTP w Go, zbudowany w wieloetapowym obrazie Dockera i uruchamiany przez GitHub Actions. Zadanie polegało też na znalezieniu dwóch błędów, które nie pozwalały kontenerowi wstać.

## Serwer

Kod jest w katalogu [`go-docker/`](go-docker/).

| Ścieżka | Odpowiedź |
|---|---|
| `GET /` | `hello from go app` |
| `GET /health` | `ok` |

Port można zmienić zmienną `PORT` (domyślnie 8080).

## Uruchomienie

```bash
cd go-docker
go run .                      # lokalnie
# albo w kontenerze:
docker compose up --build
curl --fail http://localhost:8080/health
```

## Testy

```bash
cd go-docker
go test ./...
```

Testy sprawdzają obie trasy przez `httptest` oraz to, że nieznana ścieżka trafia do trasy `/`. CI uruchamia `gofmt`, `go vet` i testy. Workflow [`deploy.yml`](.github/workflows/deploy.yml) buduje obraz, podnosi Docker Compose i czeka na `/health` z ponawianiem.

## Znalezione błędy

Oryginalne notatki są w pliku [`bledy.txt`](bledy.txt).

1. W `Dockerfile` komenda startowa wskazywała inną nazwę binarki niż ta zbudowana (`./app` zamiast `./server`), więc kontener się nie podnosił.
2. W `docker-compose.yml` mapowanie portów było błędne (`8080:8081`), a aplikacja słucha na 8080, więc health check nie mógł się połączyć.
