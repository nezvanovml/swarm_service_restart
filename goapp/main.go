package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/valyala/fasthttp"
)

// Создаём канал для приёма сигналов
var sigChan = make(chan os.Signal, 1)
var stopHealthCheck = false // Признак, что healthcheck должен возвращать 404 ошибку

var server *fasthttp.Server

var shutdownTimeout = 15 // Время (с) после которого сервис автоматически остановится
var connectionTimeout = 10 // Маскимальное время жизни соединений


func RecoveryMiddleware(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx){
		defer func(){
			if r:= recover(); r != nil {
				fmt.Println("Panic recovered:", r)
				ctx.SetStatusCode(fasthttp.StatusInternalServerError)
				fmt.Fprintf(ctx, `500 ERROR`)
			}
		}()
		next(ctx)
	}
}

func MainHandler(ctx *fasthttp.RequestCtx) {
	h := requestHandler
	h(ctx)
}

func healthCheckHAProxy(ctx *fasthttp.RequestCtx) {
	if stopHealthCheck {
		ctx.TimeoutErrorWithCode("Сервис останавливается", fasthttp.StatusNotFound)
		fmt.Fprintf(ctx, "Service is shutting down")
	} else {
		ctx.SetStatusCode(fasthttp.StatusOK)
		fmt.Fprintf(ctx, "Service OK")
	}
}

func healthCheckDocker(ctx *fasthttp.RequestCtx) {
	ctx.SetStatusCode(fasthttp.StatusOK)
	fmt.Fprintf(ctx, "Service OK")
}

func handleSignals(){
	// Используем select, чтобы дождаться сигнала
	select {
		case sig := <-sigChan:
			fmt.Printf("[%v] Received signal: %v\n", time.Now(), sig)
			stopHealthCheck = true
			fmt.Printf("[%v] Ожидаем таймаута или остановки всех соединений\n", time.Now())
			// Принудительная остановка по таймауту
			time.AfterFunc(time.Duration(shutdownTimeout)*time.Second, func(){
				fmt.Printf("[%v] Останавливаем сервер по таймауту\n", time.Now())
				server.Shutdown()
			})
			// // Остановка при отсутствии соединений - как будто работает нестабильно, лучше просто ронять сервис по таймауту
			// 	for {
			// 	if server.GetOpenConnectionsCount() == 0 {
			// 		fmt.Printf("[%v] Останавливаем сервер, 0 соединений\n", time.Now())
			// 		server.Shutdown()
			// 		break
			// 	}
			// }
			// })

			
	}
}

func main() {
	// Регистрируем обработку конкретных сигналов
	signal.Notify(sigChan, syscall.SIGINT) //, syscall.SIGTERM, syscall.SIGHUP)

	recovery := RecoveryMiddleware(MainHandler)
	server = &fasthttp.Server{
		Handler: recovery,
		ReadTimeout: time.Duration(connectionTimeout)*time.Second,
		IdleTimeout: time.Duration(connectionTimeout)*time.Second,
	}	
	go handleSignals()
	fmt.Printf("[%v] Задержка перед стартом сервера, инициализация сервиса\n", time.Now())
	time.Sleep(10*time.Second)
	fmt.Printf("[%v] Старт сервера\n", time.Now())
	if err := server.ListenAndServe(":8080"); err != nil {
		log.Fatalf("Error in ListenAndServe: %v", err)
	}
}

func requestHandler(ctx *fasthttp.RequestCtx) {
	// fmt.Println(server.GetOpenConnectionsCount(), server.GetCurrentConcurrency())
	switch string(ctx.Path()) {
		case "/health":
			// fmt.Printf("[%v] Requested /health\n", time.Now())
			healthCheckHAProxy(ctx)
		case "/health_docker":
			// fmt.Printf("[%v] Requested /health\n", time.Now())
			healthCheckDocker(ctx)
		default:
			time.Sleep(1 * time.Second) // Имитация работы внутри запроса
			fmt.Fprintf(ctx, "Hello, world!\n\n")

			fmt.Fprintf(ctx, "Request method is %q\n", ctx.Method())
			fmt.Fprintf(ctx, "RequestURI is %q\n", ctx.RequestURI())
			fmt.Fprintf(ctx, "Requested path is %q\n", ctx.Path())
			fmt.Fprintf(ctx, "Host is %q\n", ctx.Host())
			fmt.Fprintf(ctx, "Query string is %q\n", ctx.QueryArgs())
			fmt.Fprintf(ctx, "User-Agent is %q\n", ctx.UserAgent())
			fmt.Fprintf(ctx, "Connection has been established at %s\n", ctx.ConnTime())
			fmt.Fprintf(ctx, "Request has been started at %s\n", ctx.Time())
			fmt.Fprintf(ctx, "Serial request number for the current connection is %d\n", ctx.ConnRequestNum())
			fmt.Fprintf(ctx, "Your ip is %q\n\n", ctx.RemoteIP())

			fmt.Fprintf(ctx, "Raw request is:\n---CUT---\n%s\n---CUT---", &ctx.Request)

			ctx.SetContentType("text/plain; charset=utf8")

			// Set arbitrary headers
			ctx.Response.Header.Set("X-My-Header", "my-header-value")
	}
}