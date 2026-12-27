# Go + Docker + GitHub Actions

[![CI](https://github.com/TechniKsawery/github-actions-fullstack-app/actions/workflows/ci.yml/badge.svg)](https://github.com/TechniKsawery/github-actions-fullstack-app/actions/workflows/ci.yml)

Ćwiczenie z konteneryzacji i CI/CD: mały serwer HTTP w Go, zbudowany w wieloetapowym obrazie Dockera i uruchamiany przez GitHub Actions. Zadanie polegało też na znalezieniu dwóch błędów, które nie pozwalały kontenerowi wstać — opisane w [`bledy.txt`](bledy.txt).

## Serwer

Katalog [`go-docker/`](go-docker/):

| Ścieżka | Odpowiedź |
| --- | --- |
| `GET /` | `hello from go app` |
| `GET /health` | `{"status":"ok"}` |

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

Testy sprawdzają obie trasy przez `httptest`, w tym to, że nieznana ścieżka zwraca 404 zamiast strony głównej. CI uruchamia `gofmt`, `go vet` i testy, a workflow [`deploy.yml`](.github/workflows/deploy.yml) buduje obraz, podnosi `docker compose` i czeka na `/health` z ponawianiem.

## Znalezione błędy

1. W `Dockerfile` komenda startowa wskazywała inną nazwę binarki niż ta zbudowana (`./app` zamiast `./server`), więc kontener się nie podnosił.
2. W `docker-compose.yml` mapowanie portów było odwrócone (`8080:8081`), a aplikacja słucha na 8080, więc health check nie mógł się połączyć.
