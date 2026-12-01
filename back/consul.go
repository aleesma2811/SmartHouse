package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var instanceID = os.Getenv("INSTANCE_ID")

// var consulAddr = os.Getenv("CONSUL_HTTP_ADDR")
// var consulClient = &http.Client{Timeout: 5 * time.Second}

func serve(handler http.Handler, serviceName string, port int) {
	srv := &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: handler}

	sigCh := make(chan os.Signal, 1)                      // Depositar señales del sistema
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM) // Mandar a este canal lo de SIGINT y SIGTERM
	done := make(chan struct{})                           // Canal sin datos = Terminó de apagarse

	go func() {
		<-sigCh
		log.Printf("Apagando %s", instanceID)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
		close(done)
	}()

	log.Printf("%s (%s) escuchando en: %d", serviceName, instanceID, port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
	<-done
}
