package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/inmuebles/db"
	"github.com/inmuebles/events"
	"github.com/inmuebles/grpcserver"
	"github.com/inmuebles/kafkax"
	"github.com/inmuebles/models"
	"github.com/inmuebles/pb"
	"github.com/inmuebles/repository"
	"github.com/inmuebles/routes"
	"github.com/inmuebles/tlsconf"
	"github.com/smarthouse/observability"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/reflection"
)

const grpcPort = ":5002"

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func heartbeatHandler(w http.ResponseWriter, r *http.Request) {
	sqlDB, err := db.DB.DB()
	if err == nil {
		// Si se obtuvo la conexión, hacer un ping a Posgres con límite de 2s
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		err = sqlDB.PingContext(ctx)
	}
	if err != nil {
		http.Error(w, "DB unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Back alive"))
}

func main() {
	obs, shutdown := observability.Init("inmuebles")
	defer shutdown()

	db.DBConnection()

	db.DB.AutoMigrate(models.Inmueble{})

	// Inyección de dependencias
	inmuebleRepo := repository.NewInmuebleRepository(db.DB)

	kafkaBroker := envOr("KAFKA_BROKER", "kafka:9092")
	if err := kafkax.EnsureTopic(kafkaBroker, events.TopicInmuebles, 3); err != nil {
		log.Fatalf("kafka: no se pudo crear el tópico %s: %v", events.TopicInmuebles, err)
	}
	inmuebleEvents := kafkax.NewPublisher([]string{kafkaBroker}, events.TopicInmuebles)
	defer inmuebleEvents.Close()

	inmuebleHandler := routes.NewInmuebleHandler(inmuebleRepo, inmuebleEvents)

	lis, err := net.Listen("tcp", grpcPort)
	if err != nil {
		log.Fatalf("no se pudo abrir el puerto gRPC %s: %v", grpcPort, err)
	}

	// Carga de certificados
	tlsCfg, err := tlsconf.Server()
	if err != nil {
		log.Fatalf("mTLS: %v", err)
	}
	grpcSrv := grpc.NewServer(grpc.Creds(credentials.NewTLS(tlsCfg)))

	pb.RegisterInmuebleServiceServer(grpcSrv, grpcserver.NewInmuebleServer(inmuebleRepo))
	reflection.Register(grpcSrv) // permite `grpcurl list` / `describe` sin el .proto
	go func() {
		log.Printf("gRPC (InmuebleService) escuchando en %s", grpcPort)
		if err := grpcSrv.Serve(lis); err != nil {
			log.Fatalf("servidor gRPC: %v", err)
		}
	}()

	r := mux.NewRouter()
	r.Use(obs.HTTPMiddleware)
	r.Handle("/metrics", obs.MetricsHandler())

	r.HandleFunc("/", routes.HomeHandler)
	r.HandleFunc("/heartbeat", heartbeatHandler).Methods("GET")

	// Plugs routes
	r.HandleFunc("/inmuebles", inmuebleHandler.GetInmueblesHandler).Methods("GET")
	r.HandleFunc("/inmuebles/{id}", inmuebleHandler.GetInmuebleHandler).Methods("GET")
	r.HandleFunc("/inmuebles", inmuebleHandler.PostInmueblesHandler).Methods("POST")
	r.HandleFunc("/inmuebles/{id}", inmuebleHandler.UpdateInmueble).Methods("PUT")
	r.HandleFunc("/inmuebles/{id}", inmuebleHandler.DeleteInmuebleHandler).Methods("DELETE")

	log.Println("Servicio 'inmuebles' escuchando en :4002")
	serve(r, "inmuebles", 4002)
}
