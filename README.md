# api-go

Uma api construída em go, parecido com o que empresas usam em produção.

Ele terá:

* API REST com Gin
* `Makefile` para automação
* `Dockerfile` para container
* testes
* healthcheck
* estrutura usada em projetos reais

---

# 🧱 Estrutura profissional do projeto

```text
go-api
│
├── cmd
│   └── api
│       └── main.go
│
├── internal
│   ├── handlers
│   │   └── health.go
│   │
│   ├── service
│   │   └── math_service.go
│   │
│   └── service
│       └── math_service_test.go
│
├── pkg
│   └── response
│       └── response.go
│
├── configs
│   └── config.go
│
├── .github
│   └── workflows
│       └── ci.yml
│
├── Dockerfile
├── Makefile
├── go.mod
└── README.md
```

---

# 1️⃣ Inicializar o projeto

```bash
mkdir go-api
cd go-api

go mod init github.com/horadoqa/go-api
```

Instalar framework web:

```bash
go get github.com/gin-gonic/gin
```

---

# 2️⃣ API principal

📁 `cmd/api/main.go`

```go
package main

import (
	"github.com/gin-gonic/gin"

	"github.com/seu-usuario/go-api-example/internal/handlers"
)

func main() {

	router := gin.Default()

	router.GET("/health", handlers.HealthCheck)
	router.GET("/sum/:a/:b", handlers.Sum)

	router.Run(":8080")
}
```

---

# 3️⃣ Handler da API

📁 `internal/handlers/health.go`

```go
package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/seu-usuario/go-api-example/internal/service"
)

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func Sum(c *gin.Context) {

	a, _ := strconv.Atoi(c.Param("a"))
	b, _ := strconv.Atoi(c.Param("b"))

	result := service.Sum(a, b)

	c.JSON(http.StatusOK, gin.H{
		"result": result,
	})
}
```

---

# 4️⃣ Lógica de negócio

📁 `internal/service/math_service.go`

```go
package service

func Sum(a, b int) int {
	return a + b
}
```

---

# 5️⃣ Testes

📁 `internal/service/math_service_test.go`

```go
package service

import "testing"

func TestSum(t *testing.T) {

	result := Sum(2, 3)

	expected := 5

	if result != expected {
		t.Errorf("expected %d but got %d", expected, result)
	}
}
```

Isso permite que o passo do workflow execute:

```
go test -v -coverprofile=coverage.out ./...
```

---

# 6️⃣ Dockerfile

Container pronto para deploy:

```dockerfile
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY . .

RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o api ./cmd/api/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/api .

EXPOSE 8080

CMD ["./api"]
```

---

# 7️⃣ Makefile (usado em projetos reais)

```makefile
APP_NAME=go-api

run:
	go run ./cmd/api/main.go

build:
	go build -o $(APP_NAME) ./cmd/api/main.go

test:
	go test -v ./...

lint:
	golangci-lint run

docker-build:
	docker build -t $(APP_NAME) .

docker-run:
	docker run -p 8080:8080 $(APP_NAME)
```

---

# 8️⃣ Rodar o projeto

Executar API:

```bash
make run
```

Testar no navegador ou curl:

```bash
curl http://localhost:8080/health
```

Resposta:

```json
{
 "status": "ok"
}
```

Testar endpoint de soma:

```bash
curl http://localhost:8080/sum/5/7
```

Resposta:

```json
{
 "result": 12
}
```

---

# 9️⃣ Integração com seu CI

Seu pipeline vai executar:

* `go mod download`
* `golangci-lint`
* `go test`
* `go build`
* upload do binário

Sem precisar alterar nada.

---

# 🚀 Se quiser, posso te mostrar também uma **versão ainda mais profissional (nível big tech)** com:

* **Clean Architecture**
* **DDD**
* **Repository pattern**
* **PostgreSQL**
* **Docker Compose**
* **CI + CD + deploy automático**

Essa estrutura é **muito usada em entrevistas de backend Go e impressiona recrutadores**.
