# filebox

petit serveur http pour transferer des fichiers entre mes machines.
le storage est une base custom (pas de sqlite, pour apprendre).

## build / run

le front (react+ts) est dans `web/`. il est build dans `web/dist/`
qui est ensuite embarqué dans le binaire go (`go:embed`).

build complet:

```
cd web && npm install && npm run build && cd ..
go run . -addr :8080
```

`web/dist` est commité, donc sur une autre machine sans node:

```
go run . -addr :8080
```

dev avec hot reload (deux terminaux):

```
go run . -addr :8080
cd web && npm run dev      # vite sur :5173, proxy /files et /ping
```

## api

| methode | route          | description           |
| ------- | -------------- | --------------------- |
| GET     | /              | page html (upload + liste) |
| GET     | /ping          | "pong"                |
| GET     | /files         | liste json            |
| POST    | /files         | upload (multipart, champ `file`) |
| GET     | /files/{name}  | download              |
| DELETE  | /files/{name}  | supprime              |

exemples curl:

```
curl -F "file=@photo.jpg" http://localhost:8080/files
curl http://localhost:8080/files
curl -O http://localhost:8080/files/photo.jpg
curl -X DELETE http://localhost:8080/files/photo.jpg
```

## storage

tout dans un seul fichier `filebox.db`, pages de 4096 octets:
- page 0: superblock (magic GODB, page count, free list, meta head, next id)
- meta pages: liste chainee, records de 160 octets (id, taille, date, first data page, nom)
- data pages: chainees aussi, header de 6 octets puis payload
- free list: pages libres reliees par leur 4 premiers octets

les uploads sont streamés page par page (pas de ReadAll en RAM).

## todo

- limites de taille / quotas
- auth (basic? token?)
- compaction des meta pages vides
- checksums
