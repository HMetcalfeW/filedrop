# filedrop

A small HTTP service that serves the files of one directory.

## Run

```sh
go run . -dir ./public -addr :8080
curl 'http://localhost:8080/file?name=hello.txt'
```
