package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/ydb-platform/ydb-go-sdk/v3"
	yc "github.com/ydb-platform/ydb-go-yc-metadata"

	"mempalace/internal/api/serverless"
	"mempalace/internal/infra/ydbstore"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	migrate := len(args) == 1 && args[0] == "migrate"
	if len(args) != 0 && !migrate {
		return fmt.Errorf("usage: yandex [migrate]")
	}
	dsn := os.Getenv("YDB_DSN")
	if dsn == "" {
		return fmt.Errorf("YDB_DSN is required")
	}
	options := []ydb.Option{yc.WithInternalCA()}
	if migrate {
		token := os.Getenv("YDB_IAM_TOKEN")
		if token == "" {
			return fmt.Errorf("YDB_IAM_TOKEN is required for migration")
		}
		options = append(options, ydb.WithAccessTokenCredentials(token))
	} else {
		options = append(options, yc.WithCredentials())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	store, err := ydbstore.Open(ctx, dsn, options...)
	if err != nil {
		return fmt.Errorf("open YDB: %w", err)
	}
	defer store.Close()
	if migrate {
		return store.Migrate(ctx)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           serverless.New(store, os.Getenv("BACK_VERSION"), os.Getenv("REPLICA_ID")),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
	}
	return server.ListenAndServe()
}
