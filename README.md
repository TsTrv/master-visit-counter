# DevOps Homework 1: Visit Counter
 
## Цел на проектот
 
Visit Counter е мала веб апликација (и моја прва во Go) што брои посети и го запишува бројот во Redis база.
 
Целта на задачата е да покаже како апликацијата и базата се пакуваат во контејнери и се стартуваат со една команда, така што:
 
- се однесуваат исто на секој компјутер и во секоја околина (dev, test, prod),
- податоците во база остануваат и кога контејнерите ќе се избришат,
- env деталите не одат на Git од безбедносни причини
 
## Како да ја стартувате
 
Потребен е Docker со Docker Compose.
 
```
git clone https://github.com/TsTrv/master-visit-counter.git
cd master-visit-counter
cp .env.example .env
```
 
Во `.env` внесете ја лозинката за базата во `REDIS_PASSWORD=`, па стартувајте со:
 
```
docker compose up -d --build
```
 
Апликацијата е достапна на http://localhost:8080. Секое отворање преку browser (`GET /`) додава една посета. Ако двајца ја отворат во исто време, се бројат и двете посети (нема race condition).
 
Ако портата 8080 е зафатена, постојат две опции:
 
1. Најдете која програма ја користи портата и исклучете ја (macOS и Linux):
 
```
lsof -nP -iTCP:8080 -sTCP:LISTEN
kill -9 <PID>
```
 
Потоа повторно стартувајте со `docker compose up -d`.

2. Сменете ја портата во `compose.yaml` кај `ports`, на пример `"8081:${PORT:-8080}"`, и отворете http://localhost:8081 или било која друга порта на која сте ја стартувале апликацијата


За стопирање:
 
```
docker compose down
```
 
## Како е составена
 
| Дел | Улога |
|---|---|
| `app` | Go апликација. `GET /` ја брои посетата, а `GET /health` враќа `ok` ако апликацијата работи |
| `redis` | База што го чува бројот на посети |
| `redis-data` | Именуван волумен за податоците |
| `backend` | Сопствена мрежа преку која `app` стигнува до `redis` |
 
## Големина на Docker Image
 
```
$ docker images master-visit-counter

IMAGE                        ID             DISK USAGE   CONTENT SIZE   EXTRA
master-visit-counter:1.0.0   993068d37e44       33.4MB           11MB    U
```

## Published Docker Image

Верзијата `1.0.0` е во GitHub Container Registry:

```
docker pull ghcr.io/tstrv/master-visit-counter:1.0.0
```

https://github.com/TsTrv/master-visit-counter/pkgs/container/master-visit-counter
 
## Апликацијата во browser
 
![Апликацијата во browser](docs/devops_hwork_1.png)
 
## Data persistence
 
```
$ curl http://localhost:8080
Visits: 13
 
$ docker compose down
 ✔ Container master-visit-counter-app-1   Removed
 ✔ Container master-visit-counter-redis-1 Removed
 ✔ Network master-visit-counter_backend   Removed
 
$ docker volume ls
DRIVER    VOLUME NAME
...
local     master-visit-counter_redis-data
 
$ docker compose up -d
 ✔ Network master-visit-counter_backend   Created
 ✔ Container master-visit-counter-redis-1 Healthy
 ✔ Container master-visit-counter-app-1   Started
 
$ curl http://localhost:8080
Visits: 14
```
 
Контејнерите се бришат, но бројот продолжува бидејќи Redis ги чува податоците во волуменот `redis-data`.