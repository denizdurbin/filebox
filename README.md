# filebox

petit serveur http pour transferer des fichiers entre mes machines.
le storage est une base custom (pas de sqlite, pour apprendre).

## build / run

```
go build ./...
./filebox -addr :8080 -db filebox.db
```

ou directement:

```
go run . -addr :8080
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
