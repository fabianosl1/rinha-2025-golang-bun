package main

import (
	"log"
	"net"
	"os"
	"rinha-backend/internal/handler"
	"rinha-backend/internal/service"

	"github.com/go-redis/redis"
	"github.com/valyala/fasthttp"
)

func main() {
	socketPath := os.Getenv("SOCKET_PATH")
	redisPath := os.Getenv("REDIS_PATH")

	listener, err := setupSocket(socketPath)

	if err != nil {
		log.Fatalf("Erro na configuração do socket:%v", err)
	}

	redisClient := setupRedis(redisPath)

	paymentService := service.NewPaymentService(redisClient)
	handler.SetPaymentService(paymentService)

	defer listener.Close()

	if err := fasthttp.Serve(listener, mainHandler); err != nil {
		log.Fatalf("Erro ao iniciar o servidor:%v", err)
	}
}

func mainHandler(ctx *fasthttp.RequestCtx) {
	switch string(ctx.Path()) {

	case "/payments":
		handler.ProcessPayment(ctx)

	case "/payments-summary":
		handler.SummaryPayments(ctx)

	case "/purge-payments":
		handler.PurgeDatabase(ctx)

	default:
		ctx.SetStatusCode(fasthttp.StatusNotFound)
	}
}

func setupRedis(path string) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Network:      "unix",
		Addr:         path,
		MinIdleConns: 16,
	})

	return client
}

func setupSocket(path string) (net.Listener, error) {
	if _, err := os.Stat(path); err == nil {
		if err := os.Remove(path); err != nil {
			return nil, err
		}
	}

	listener, err := net.Listen("unix", path)

	if err != nil {
		return nil, err
	}

	if err := os.Chmod(path, 0666); err != nil {
		return nil, err
	}

	return listener, nil
}
