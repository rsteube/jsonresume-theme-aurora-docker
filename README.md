# jsonresume-theme-aurora-docker

[jsonresume-theme-aurora](https://github.com/saurabh73/jsonresume-theme-aurora) rewritten as a simple Go server using `html/template` with qr code generation.

## getting started

edit `resume/resume.json`

```sh
go run .
```

then open [localhost:8080](http://localhost:8080)

## Configuration

| variable   | default | description                          |
| ---------- | ------- | ------------------------------------ |
| `THEME_NO` | `0`     | initial theme (see sidebar selector) |
| `ADDR`     | `:8080` | http listen address                  |

## local development

```sh
go run .
go run . path/to/resume.json
```
